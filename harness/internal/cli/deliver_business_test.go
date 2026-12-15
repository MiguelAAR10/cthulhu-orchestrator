package cli

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestDeliverRejectsUncoveredObligation(t *testing.T) {
	const cases = `{"obligaciones":["FR1","FR2"],"casos":[{"id":"confirm","obligacion":"FR1","expected":[{"tipo":"confirmar"}]}]}`
	f := deliveryWithCases(t, deliveryChange, nil, cases)
	f.ready()
	raw, err := json.Marshal(map[string]string{"sha": f.sha, "revision": f.revision, "cases_sha256": fmt.Sprintf("%x", sha256.Sum256([]byte(cases))), "results_json": `[{"id":"confirm","estado":"completo","acciones":[{"tipo":"confirmar"}]}]`})
	if err != nil {
		t.Fatal(err)
	}
	f.write(f.evidenceFile("business", ".json"), string(raw))
	f.call(1, "refused business-pending:", "--merge")
	result, err := os.ReadFile(f.evidenceFile("business-report", ".json"))
	if err != nil || !strings.Contains(string(result), `"id": "FR2"`) || !strings.Contains(string(result), `"estado": "pendiente"`) || f.calls("pr merge ") != 0 {
		t.Fatalf("expected pending report and no merge: %s %v", result, err)
	}
}
