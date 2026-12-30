// SPDX-License-Identifier: MPL-2.0
package equivalence

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
	"time"

	"github.com/DevCoff/FireSymbio/internal/selector"
	"github.com/DevCoff/FireSymbio/internal/storage"
)

func seedScaleStore(dir, proj string, total int) string {
	domains := [][3]string{
		{"frete", "Calcular frete somente no fechamento do pedido", "src/frete.js"},
		{"rodape", "Manter rodapé estático sem scripts externos", "src/rodape.js"},
		{"cupom", "Aplicar cupom promocional apenas no servidor", "src/cupom.js"},
		{"catalogo", "Paginar listagem de catálogo com limite fixo", "src/catalogo.js"},
		{"busca", "Indexar busca textual com normalização offline", "src/busca.js"},
		{"relatorio", "Gerar relatório financeiro em lote assíncrono", "src/relatorio.js"},
		{"notificacao", "Agrupar envio de notificação por janela", "src/notificacao.js"},
		{"perfil", "Restringir edição de perfil ao próprio titular", "src/perfil.js"},
		{"pagamento", "Registrar recibo de pagamento com hash único", "src/pagamento.js"},
		{"auditoria", "Persistir trilha de auditoria sem dados sensíveis", "src/auditoria.js"},
		{"cache", "Invalidar cache de vitrine ao publicar preço", "src/cache.js"},
		{"webhook", "Verificar assinatura HMAC em webhook externo", "src/webhook.js"},
	}
	now := "2026-12-29T00:00:00.000Z"
	dec2 := "DEC-002"
	dec1 := "DEC-001"
	list := []storage.Decision{
		{ID: "DEC-001", Decision: "Descontar estoque ao adicionar item no carrinho", Why: "Regra inicial substituída", Tags: []string{"carrinho", "estoque"}, Refs: []string{"src/carrinho.js"}, Status: "superseded", SupersededBy: &dec2, CreatedAt: now},
		{ID: "DEC-002", Decision: "Descontar só itens confirmados no carrinho", Why: "Preservar adições posteriores antes do pagamento", Tags: []string{"carrinho", "checkout"}, Refs: []string{"src/carrinho.js"}, Status: "active", Replaces: &dec1, CreatedAt: now},
		{ID: "DEC-003", Decision: "Processar cada confirmação de carrinho apenas uma vez com chave idempotente", Why: "Evitar cobrança ou baixa duplicada em reenvio", Tags: []string{"carrinho", "confirmacao"}, Refs: []string{"src/confirmacao.js"}, Status: "active", CreatedAt: now},
	}
	for i := 4; i <= total; i++ {
		d := domains[(i-4)%len(domains)]
		id := fmt.Sprintf("DEC-%03d", i)
		status := "active"
		var sup *string
		if i%10 == 0 && i < total {
			status = "superseded"
			next := fmt.Sprintf("DEC-%03d", i+1)
			sup = &next
		}
		list = append(list, storage.Decision{
			ID: id, Decision: fmt.Sprintf("%s (cenário %d)", d[1], i),
			Why:  fmt.Sprintf("Motivo operacional do módulo %s #%d", d[0], i),
			Tags: []string{d[0], fmt.Sprintf("mod-%d", (i%12)+1)}, Refs: []string{d[2]},
			Status: status, SupersededBy: sup, CreatedAt: now,
		})
	}
	id := fmt.Sprintf("loja-%d", total)
	rec := storage.ProjectRecord{
		Version: 2, ID: id, Name: "loja", RootPath: proj,
		CreatedAt: now, Signals: []string{"Node.js"}, Guides: []string{}, Decisions: list,
	}
	_ = os.MkdirAll(filepath.Join(dir, "projects"), 0o700)
	b, _ := json.Marshal(rec)
	_ = os.WriteFile(filepath.Join(dir, "projects", id+".json"), b, 0o600)
	return id
}

func setupBenchProjectFiles(proj string) {
	_ = os.MkdirAll(filepath.Join(proj, "src"), 0o755)
	files := []string{
		"carrinho.js", "confirmacao.js", "frete.js", "rodape.js", "cupom.js",
		"catalogo.js", "busca.js", "relatorio.js", "notificacao.js", "perfil.js",
		"pagamento.js", "auditoria.js", "cache.js", "webhook.js",
	}
	for _, f := range files {
		_ = os.WriteFile(filepath.Join(proj, "src", f), []byte("// "+f), 0o600)
	}
}

func percentileFloat(vals []float64, p float64) float64 {
	cp := append([]float64{}, vals...)
	sort.Float64s(cp)
	idx := int((p/100.0)*float64(len(cp))+0.999999) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(cp) {
		idx = len(cp) - 1
	}
	return cp[idx]
}

// TestGoInProcessScaleTimings outputs median/p95 in-process metrics when FIRESYMBIO_PRINT_BENCH=1.
func TestGoInProcessScaleTimings(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "store")
	proj := filepath.Join(base, "loja")
	setupBenchProjectFiles(proj)
	t.Setenv("FIRESYMBIO_HOME", home)

	type scaleRow struct {
		Scale       int     `json:"scale"`
		DetMedianMs float64 `json:"detMedianMs"`
		DetP95Ms    float64 `json:"detP95Ms"`
		CmpMedianMs float64 `json:"cmpMedianMs"`
		CmpP95Ms    float64 `json:"cmpP95Ms"`
		HeapAllocMB float64 `json:"heapAllocMb"`
		SysMemMB    float64 `json:"sysMemMb"`
		DetChars    int     `json:"detChars"`
		CmpChars    int     `json:"cmpChars"`
		SelectedCnt int     `json:"selectedCount"`
	}
	scales := []int{10, 50, 100, 500, 1000}
	rows := []scaleRow{}
	for _, sc := range scales {
		id := seedScaleStore(home, proj, sc)
		detTimes, cmpTimes := make([]float64, 0, 15), make([]float64, 0, 15)
		var detChars, cmpChars, selCnt int
		for w := 0; w < 2; w++ {
			res, _ := selector.SelectContext(id, "Corrigir confirmação do carrinho", true)
			_ = selector.RenderContextResult(res, 1500, false)
		}
		for r := 0; r < 15; r++ {
			t0 := time.Now()
			res, err := selector.SelectContext(id, "Corrigir confirmação do carrinho", true)
			if err != nil {
				t.Fatal(err)
			}
			out := selector.RenderContextResult(res, 1500, false)
			detTimes = append(detTimes, float64(time.Since(t0).Microseconds())/1000.0)
			detChars = len([]rune(out.Text))
			selCnt = len(out.Selected)

			t1 := time.Now()
			res2, _ := selector.SelectContext(id, "Corrigir confirmação do carrinho", true)
			out2 := selector.RenderContextResult(res2, 1500, true)
			cmpTimes = append(cmpTimes, float64(time.Since(t1).Microseconds())/1000.0)
			cmpChars = len([]rune(out2.Text))
		}
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		rows = append(rows, scaleRow{
			Scale: sc, DetMedianMs: percentileFloat(detTimes, 50), DetP95Ms: percentileFloat(detTimes, 95),
			CmpMedianMs: percentileFloat(cmpTimes, 50), CmpP95Ms: percentileFloat(cmpTimes, 95),
			HeapAllocMB: float64(m.HeapAlloc) / 1048576.0, SysMemMB: float64(m.Sys) / 1048576.0,
			DetChars: detChars, CmpChars: cmpChars, SelectedCnt: selCnt,
		})
	}
	if os.Getenv("FIRESYMBIO_PRINT_BENCH") == "1" {
		b, _ := json.Marshal(rows)
		fmt.Println("GO_INPROC_BENCH=" + string(b))
	}
}
