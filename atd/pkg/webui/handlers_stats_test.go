package webui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"atd-tools/pkg/atom"
	"atd-tools/pkg/exploration"

	"github.com/gin-gonic/gin"
)

// @test-link [[specification_atd_atom_retirement]]
func TestHandleStatsCountsDeprecatedSeparately(t *testing.T) {
	gin.SetMode(gin.TestMode)
	s := &Server{explorer: &exploration.Explorer{Graph: &exploration.DependencyGraph{Atoms: map[string]*atom.AtomData{
		"rule_live": {ID: "rule_live", Status: "STABLE", Layer: "ARCHITECTURE", Parents: []string{"x"}},
		"rule_old":  {ID: "rule_old", Status: "DEPRECATED", Layer: "ARCHITECTURE"},
	}}}}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	s.handleStats(c)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	var got struct {
		Total      int
		Deprecated int
		Orphans    int
		ByStatus   map[string]int
		ByLayer    map[string]int
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Total != 1 || got.Deprecated != 1 || got.Orphans != 0 {
		t.Errorf("Total=%d Deprecated=%d Orphans=%d, want 1, 1, 0", got.Total, got.Deprecated, got.Orphans)
	}
	if got.ByStatus["DEPRECATED"] != 0 || got.ByLayer["ARCHITECTURE"] != 1 {
		t.Errorf("DEPRECATED atoms must stay out of ByStatus/ByLayer, got %v / %v", got.ByStatus, got.ByLayer)
	}
}
