package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"testing"

	"mindora/backend/internal/services"
)

// Dry run of every prelim job against a fake server: selection sizes and zero invalid items.
func TestPrelimJobsDryRun(t *testing.T) {
	b, err := os.ReadFile("../../../ML/eval/config/prelim.json")
	if err != nil {
		t.Fatal(err)
	}
	var cfg prelimConfig
	if err := json.Unmarshal(b, &cfg); err != nil {
		t.Fatal(err)
	}
	jobs, err := buildPrelimJobs(cfg, datasetDir)
	if err != nil {
		t.Fatal(err)
	}
	count := map[string]int{}
	for _, j := range jobs {
		count[j.exp]++
	}
	if count["E1"] != 30 || count["E2"] != 35 {
		t.Fatalf("selection %v", count)
	}
	fg := &fakeGroq{}
	srv := httptest.NewServer(fg)
	defer srv.Close()
	ec := newTestEval(t, srv, condFull)
	db := newFakeDB()
	svc := services.NewAIService(ec, db.Tasks, db.Study, db.Focus, db.Lifestyle, db.Predictions, nil)
	for _, j := range jobs {
		ec.check = nil
		if _, err := j.run(svc, db, ec); err != nil {
			t.Errorf("%s %s: %v", j.exp, j.id, err)
		}
	}
	if len(fg.bodies) != 65 {
		t.Fatalf("server hits %d", len(fg.bodies))
	}
}
