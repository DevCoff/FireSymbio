# SPDX-License-Identifier: MPL-2.0
﻿# Measures Node.js vs Go using the SAME Windows OS kernel process memory counters
# (PeakWorkingSetSize / PeakPagefileUsage via psapi.dll!GetProcessMemoryInfo)
# and explicitly separates cold run #1 from warm runs (median & p95).
$ErrorActionPreference = "Stop"

Add-Type -TypeDefinition @"
using System;
using System.Diagnostics;
using System.Runtime.InteropServices;

public static class OsProcBench {
    [StructLayout(LayoutKind.Sequential)]
    private struct PROCESS_MEMORY_COUNTERS {
        public uint cb;
        public uint PageFaultCount;
        public UIntPtr PeakWorkingSetSize;
        public UIntPtr WorkingSetSize;
        public UIntPtr QuotaPeakPagedPoolUsage;
        public UIntPtr QuotaPagedPoolUsage;
        public UIntPtr QuotaPeakNonPagedPoolUsage;
        public UIntPtr QuotaNonPagedPoolUsage;
        public UIntPtr PagefileUsage;
        public UIntPtr PeakPagefileUsage;
    }

    [DllImport("psapi.dll", SetLastError = true)]
    private static extern bool GetProcessMemoryInfo(
        IntPtr hProcess,
        out PROCESS_MEMORY_COUNTERS counters,
        uint size
    );

    public struct RunMetric {
        public double ElapsedMs;
        public double PeakWorkingSetMb;
        public double PeakCommitMb;
        public int ExitCode;
    }

    public static RunMetric RunOnce(string fileName, string arguments, string storeHome) {
        var psi = new ProcessStartInfo(fileName, arguments) {
            UseShellExecute = false,
            RedirectStandardOutput = true,
            RedirectStandardError = true,
            CreateNoWindow = true
        };
        psi.EnvironmentVariables["FIRESYMBIO_HOME"] = storeHome;

        var sw = Stopwatch.StartNew();
        using (var proc = Process.Start(psi)) {
            string _out = proc.StandardOutput.ReadToEnd();
            string _err = proc.StandardError.ReadToEnd();
            proc.WaitForExit();
            sw.Stop();

            var pmc = new PROCESS_MEMORY_COUNTERS();
            pmc.cb = (uint)Marshal.SizeOf(typeof(PROCESS_MEMORY_COUNTERS));
            GetProcessMemoryInfo(proc.Handle, out pmc, pmc.cb);

            return new RunMetric {
                ElapsedMs = sw.Elapsed.TotalMilliseconds,
                PeakWorkingSetMb = pmc.PeakWorkingSetSize.ToUInt64() / 1048576.0,
                PeakCommitMb = pmc.PeakPagefileUsage.ToUInt64() / 1048576.0,
                ExitCode = proc.ExitCode
            };
        }
    }
}
"@

function Get-Percentile([double[]]$Values, [double]$Pct) {
    $sorted = $Values | Sort-Object
    $idx = [Math]::Min($sorted.Count - 1, [Math]::Max(0, [int][Math]::Ceiling(($Pct / 100.0) * $sorted.Count) - 1))
    return [Math]::Round($sorted[$idx], 2)
}

function Measure-Series([string]$Bin, [string]$ArgLine, [string]$StoreHome, [int]$WarmRounds) {
    $cold = [OsProcBench]::RunOnce($Bin, $ArgLine, $StoreHome)
    if ($cold.ExitCode -ne 0) { throw "Command failed ($Bin $ArgLine): exit $($cold.ExitCode)" }
    $times = New-Object System.Collections.Generic.List[double]
    $rssList = New-Object System.Collections.Generic.List[double]
    $commitList = New-Object System.Collections.Generic.List[double]
    for ($i = 0; $i -lt $WarmRounds; $i++) {
        $m = [OsProcBench]::RunOnce($Bin, $ArgLine, $StoreHome)
        if ($m.ExitCode -ne 0) { throw "Warm run failed: exit $($m.ExitCode)" }
        $times.Add($m.ElapsedMs)
        $rssList.Add($m.PeakWorkingSetMb)
        $commitList.Add($m.PeakCommitMb)
    }
    return [ordered]@{
        coldMs            = [Math]::Round($cold.ElapsedMs, 2)
        coldPeakRssMb     = [Math]::Round($cold.PeakWorkingSetMb, 2)
        warmMedianMs      = Get-Percentile $times.ToArray() 50
        warmP95Ms         = Get-Percentile $times.ToArray() 95
        warmPeakRssMedMb  = Get-Percentile $rssList.ToArray() 50
        warmPeakCommitMb  = Get-Percentile $commitList.ToArray() 50
    }
}

$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$nodeExe = (Get-Command node).Source
$nodeScript = Join-Path $repoRoot "firesymbio.mjs"
$goBin = Join-Path $repoRoot "dist\firesymbio.exe"
if (-not (Test-Path $goBin)) { throw "Missing $goBin; build it first." }

$tmpBase = Join-Path ([System.IO.Path]::GetTempPath()) ("fs-osbench-" + [guid]::NewGuid().ToString("N"))
$storeHome = Join-Path $tmpBase "store"
$projDir = Join-Path $tmpBase "loja"
$goColdCopy = Join-Path $tmpBase "firesymbio-cold.exe"
New-Item -ItemType Directory -Path (Join-Path $projDir "src"), (Join-Path $storeHome "projects") -Force | Out-Null
Copy-Item $goBin $goColdCopy

try {
    # Seed 10, 50, 100, 500, 1000 decision fixtures identically via Node helper.
    $seedJs = @"
import { writeFileSync } from 'node:fs';
import { join } from 'node:path';
const proj = process.argv[1], home = process.argv[2];
const domains = [
  ['frete','Calcular frete somente no fechamento do pedido','src/frete.js'],
  ['rodape','Manter rodapé estático sem scripts externos','src/rodape.js'],
  ['cupom','Aplicar cupom promocional apenas no servidor','src/cupom.js'],
  ['catalogo','Paginar listagem de catálogo com limite fixo','src/catalogo.js'],
  ['busca','Indexar busca textual com normalização offline','src/busca.js'],
  ['relatorio','Gerar relatório financeiro em lote assíncrono','src/relatorio.js'],
];
writeFileSync(join(proj,'src','carrinho.js'),'// c');
writeFileSync(join(proj,'src','confirmacao.js'),'// c');
for (const [,,ref] of domains) writeFileSync(join(proj,ref),'// x');
const now = '2026-12-29T00:00:00.000Z';
for (const scale of [10, 50, 100, 500, 1000]) {
  const list = [
    { id:'DEC-001', decision:'Descontar estoque ao adicionar', why:'Antiga', tags:['carrinho','estoque'], refs:['src/carrinho.js'], status:'superseded', replaces:null, supersededBy:'DEC-002', createdAt:now },
    { id:'DEC-002', decision:'Descontar só itens confirmados no carrinho', why:'Preservar adições', tags:['carrinho','checkout'], refs:['src/carrinho.js'], status:'active', replaces:'DEC-001', supersededBy:null, createdAt:now },
    { id:'DEC-003', decision:'Processar confirmação de carrinho uma vez', why:'Idempotência', tags:['carrinho','confirmacao'], refs:['src/confirmacao.js'], status:'active', replaces:null, supersededBy:null, createdAt:now },
  ];
  for (let i = 4; i <= scale; i++) {
    const [tag, text, ref] = domains[(i - 4) % domains.length];
    const sup = i % 10 === 0 && i < scale;
    list.push({ id: 'DEC-' + String(i).padStart(3,'0'), decision: text + ' (' + i + ')', why: 'Motivo ' + i, tags: [tag], refs: [ref], status: sup ? 'superseded' : 'active', replaces: null, supersededBy: sup ? 'DEC-' + String(i+1).padStart(3,'0') : null, createdAt: now });
  }
  writeFileSync(join(home,'projects','loja-' + scale + '.json'), JSON.stringify({ version:2, id:'loja-' + scale, name:'loja', rootPath:proj, createdAt:now, signals:['Node.js'], guides:[], decisions:list }));
}
"@
    & $nodeExe --input-type=module -e $seedJs $projDir $storeHome
    if ($LASTEXITCODE -ne 0) { throw "Seeding failed" }

    $startupNode = Measure-Series $nodeExe "`"$nodeScript`" --help" $storeHome 15
    $startupGo   = Measure-Series $goColdCopy "--help" $storeHome 15

    $scalesOut = @()
    foreach ($sc in @(10, 50, 100, 500, 1000)) {
        $id = "loja-$sc"
        $nArgs = "`"$nodeScript`" context $id `"Corrigir confirmação do carrinho`" --max-chars 1500 --compact"
        $gArgs = "context $id `"Corrigir confirmação do carrinho`" --max-chars 1500 --compact"
        $scalesOut += [ordered]@{
            scale = $sc
            node  = Measure-Series $nodeExe $nArgs $storeHome 11
            go    = Measure-Series $goBin   $gArgs $storeHome 11
        }
    }

    $report = [ordered]@{
        metric  = "Windows psapi.dll GetProcessMemoryInfo: PeakWorkingSetSize (Peak OS RSS) & PeakPagefileUsage (Peak Commit)"
        startup = [ordered]@{ node = $startupNode; go = $startupGo }
        scales  = $scalesOut
    }
    $report | ConvertTo-Json -Depth 6
} finally {
    Remove-Item -Recurse -Force $tmpBase -ErrorAction SilentlyContinue
}
