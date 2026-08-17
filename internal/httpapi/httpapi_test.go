package httpapi

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6*math.Max(1, math.Abs(a)) }

// call puts a request through the handler and answers with the status and the body,
// which is always JSON.
func call(t *testing.T, method, path, body string) (int, map[string]any) {
	t.Helper()
	var request *http.Request
	if body == "" {
		request = httptest.NewRequest(method, path, nil)
	} else {
		request = httptest.NewRequest(method, path, strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
	}
	recorder := httptest.NewRecorder()
	Handler().ServeHTTP(recorder, request)
	var out map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &out); err != nil {
		t.Fatalf("%s %s answered with something that is not JSON: %v\n%s",
			method, path, err, recorder.Body.String())
	}
	return recorder.Code, out
}

func ok(t *testing.T, method, path, body string) map[string]any {
	t.Helper()
	status, out := call(t, method, path, body)
	if status != http.StatusOK {
		t.Fatalf("%s %s = %d, want 200: %v", method, path, status, out)
	}
	return out
}

func refused(t *testing.T, method, path, body string, want int, says string) {
	t.Helper()
	status, out := call(t, method, path, body)
	if status != want {
		t.Errorf("%s %s %s = %d, want %d: %v", method, path, body, status, want, out)
		return
	}
	reason, held := out["error"].(string)
	if !held {
		t.Errorf("%s %s %s answered %d with no reason: %v", method, path, body, status, out)
		return
	}
	if !strings.Contains(reason, says) {
		t.Errorf("%s %s %s says %q, want it to mention %q", method, path, body, reason, says)
	}
}

func number(t *testing.T, out map[string]any, key string) float64 {
	t.Helper()
	held, is := out[key].(float64)
	if !is {
		t.Fatalf("%q is %v, which is not a number", key, out[key])
	}
	return held
}

func TestHealthz(t *testing.T) {
	out := ok(t, "GET", "/healthz", "")
	if out["ok"] != true {
		t.Errorf("ok = %v", out["ok"])
	}
	if got := number(t, out, "elements"); got != 40 {
		t.Errorf("elements = %v, want 40", got)
	}
	if got := number(t, out, "examples"); got != 7 {
		t.Errorf("examples = %v, want 7", got)
	}
	routes, is := out["routes"].([]any)
	if !is || len(routes) != len(Routes()) {
		t.Errorf("routes = %v, want the %d this tool answers on", out["routes"], len(Routes()))
	}
}

func TestElementsAndExamples(t *testing.T) {
	out := ok(t, "GET", "/elements", "")
	if got := number(t, out, "count"); got != 40 {
		t.Errorf("count = %v, want 40", got)
	}
	held, is := out["elements"].([]any)
	if !is || len(held) != 40 {
		t.Fatalf("elements has %v entries", out["elements"])
	}
	first, is := held[0].(map[string]any)
	if !is || first["symbol"] != "H" {
		t.Errorf("the first element is %v, want hydrogen", held[0])
	}

	out = ok(t, "GET", "/examples", "")
	if got := number(t, out, "count"); got != 7 {
		t.Errorf("count = %v, want 7", got)
	}
	shelf, is := out["examples"].([]any)
	if !is || len(shelf) != 7 {
		t.Fatalf("examples has %v entries", out["examples"])
	}
	names := map[string]bool{}
	for _, one := range shelf {
		entry, is := one.(map[string]any)
		if !is {
			t.Fatalf("an example came back as %v", one)
		}
		names[entry["name"].(string)] = true
	}
	for _, want := range []string{"rust", "thermite", "limewater", "burning-carbon"} {
		if !names[want] {
			t.Errorf("/examples leaves %s out", want)
		}
	}
}

func TestMass(t *testing.T) {
	out := ok(t, "POST", "/mass", `{"formulas":["H2O","Fe2(SO4)3","CuSO4*5H2O","SO4^2-"]}`)
	if got := number(t, out, "count"); got != 4 {
		t.Fatalf("count = %v, want 4", got)
	}
	held, is := out["formulas"].([]any)
	if !is || len(held) != 4 {
		t.Fatalf("formulas has %v entries", out["formulas"])
	}
	cases := []struct {
		flat   string
		mass   float64
		atoms  float64
		charge float64
	}{
		{"H2O", 18.015, 3, 0},
		{"Fe2S3O12", 399.858, 17, 0},
		{"CuSO9H10", 249.677, 21, 0},
		{"SO4^2-", 96.056, 5, -2},
	}
	for at, one := range cases {
		entry := held[at].(map[string]any)
		if entry["flat"] != one.flat {
			t.Errorf("formula %d came back flat as %v, want %s", at, entry["flat"], one.flat)
		}
		if got := number(t, entry, "mass"); !near(got, one.mass) {
			t.Errorf("%s weighs %v, want %v", one.flat, got, one.mass)
		}
		if got := number(t, entry, "atoms"); got != one.atoms {
			t.Errorf("%s has %v atoms, want %v", one.flat, got, one.atoms)
		}
		if got := number(t, entry, "charge"); got != one.charge {
			t.Errorf("%s carries %v, want %v", one.flat, got, one.charge)
		}
	}
	shares := held[0].(map[string]any)["composition"].([]any)
	if len(shares) != 2 {
		t.Fatalf("water is made of %d things", len(shares))
	}
	hydrogen := shares[0].(map[string]any)
	if hydrogen["symbol"] != "H" || !near(number(t, hydrogen, "percent"), 11.190674) {
		t.Errorf("the hydrogen share of water is %v", hydrogen)
	}
}

func TestBalance(t *testing.T) {
	out := ok(t, "POST", "/balance", `{"equation":"Fe + O2 -> Fe2O3"}`)
	if out["balanced"] != "4 Fe + 3 O2 -> 2 Fe2O3" {
		t.Fatalf("balanced = %v", out["balanced"])
	}
	if out["written"] != "Fe + O2 -> Fe2O3" {
		t.Errorf("written = %v", out["written"])
	}
	if out["verified"] != true || out["agrees"] != true || out["ionic"] != false {
		t.Errorf("verified = %v, agrees = %v, ionic = %v", out["verified"], out["agrees"], out["ionic"])
	}
	if got := number(t, out, "rank"); got != 2 {
		t.Errorf("rank = %v, want 2", got)
	}
	if got := number(t, out, "freedom"); got != 1 {
		t.Errorf("freedom = %v, want 1", got)
	}
	left, right := number(t, out, "massLeft"), number(t, out, "massRight")
	if !near(left, 319.374) || !near(right, 319.374) {
		t.Errorf("massLeft = %v and massRight = %v, want 319.374 both", left, right)
	}
	coefficients, is := out["coefficients"].([]any)
	if !is || len(coefficients) != 3 {
		t.Fatalf("coefficients = %v", out["coefficients"])
	}
	species, is := out["species"].([]any)
	if !is || len(species) != 3 {
		t.Fatalf("species = %v", out["species"])
	}
	want := []struct {
		flat        string
		side        string
		coefficient float64
		mass        float64
	}{
		{"Fe", "left", 4, 55.845},
		{"O2", "left", 3, 31.998},
		{"Fe2O3", "right", 2, 159.687},
	}
	for at, one := range want {
		entry := species[at].(map[string]any)
		if entry["flat"] != one.flat || entry["side"] != one.side {
			t.Errorf("species %d = %v, want %s on the %s", at, entry, one.flat, one.side)
		}
		if got := number(t, entry, "coefficient"); got != one.coefficient {
			t.Errorf("%s has a coefficient of %v, want %v", one.flat, got, one.coefficient)
		}
		if got := number(t, entry, "mass"); !near(got, one.mass) {
			t.Errorf("%s weighs %v g/mol, want %v: a balancing changes no formula",
				one.flat, got, one.mass)
		}
	}
}

func TestBalanceAnExampleAndAnIonicOne(t *testing.T) {
	out := ok(t, "POST", "/balance", `{"example":"thermite"}`)
	if out["balanced"] != "2 Al + Fe2O3 -> Al2O3 + 2 Fe" {
		t.Errorf("balanced = %v", out["balanced"])
	}
	out = ok(t, "POST", "/balance", `{"example":"permanganate"}`)
	if out["balanced"] != "MnO4^- + 5 Fe^2+ + 8 H^+ -> Mn^2+ + 5 Fe^3+ + 4 H2O" {
		t.Errorf("balanced = %v", out["balanced"])
	}
	if out["ionic"] != true {
		t.Errorf("ionic = %v, want true", out["ionic"])
	}
	elements, is := out["elements"].([]any)
	if !is || len(elements) == 0 || elements[len(elements)-1] != "charge" {
		t.Errorf("elements = %v, want the charge row last", out["elements"])
	}
}

func TestBalanceRefuses(t *testing.T) {
	refused(t, "POST", "/balance", `{}`, http.StatusBadRequest, "give an equation")
	refused(t, "POST", "/balance", `{"equation":"Fe + O2 -> Fe2O3","example":"rust"}`,
		http.StatusBadRequest, "not both")
	refused(t, "POST", "/balance", `{"example":"nosuch"}`, http.StatusBadRequest, "there is no example called")
	refused(t, "POST", "/balance", `{"example":"burning-carbon"}`,
		http.StatusBadRequest, "does not determine its own coefficients")
	refused(t, "POST", "/balance", `{"equation":"Fe + O2"}`, http.StatusBadRequest, "has no arrow")
	refused(t, "POST", "/balance", `{"equation":"Fe -> O2"}`, http.StatusBadRequest, "cannot be balanced")
}

func TestYieldForwards(t *testing.T) {
	out := ok(t, "POST", "/yield", `{"example":"rust","amounts":[{"formula":"Fe","grams":100}]}`)
	if out["balanced"] != "4 Fe + 3 O2 -> 2 Fe2O3" {
		t.Fatalf("balanced = %v", out["balanced"])
	}
	if out["backwards"] != false {
		t.Errorf("backwards = %v", out["backwards"])
	}
	if out["limiting"] != "Fe" {
		t.Errorf("limiting = %v, want Fe", out["limiting"])
	}
	if got := number(t, out, "extent"); !near(got, 0.447667651535) {
		t.Errorf("extent = %v, want 0.447667651535", got)
	}
	if got := number(t, out, "yield"); !near(got, 142.973408541) {
		t.Errorf("yield = %v, want 142.973408541", got)
	}
	if out["closes"] != true {
		t.Errorf("closes = %v", out["closes"])
	}
	if _, held := out["target"]; held {
		t.Errorf("a plan worked forwards has no target, and this one says %v", out["target"])
	}
}

func TestYieldBackwardsHasNoLimitingReagent(t *testing.T) {
	out := ok(t, "POST", "/yield", `{"example":"limewater","target":{"formula":"CO2","grams":10}}`)
	if out["balanced"] != "CaCO3 + 2 HCl -> CaCl2 + H2O + CO2" {
		t.Fatalf("balanced = %v", out["balanced"])
	}
	if out["backwards"] != true {
		t.Errorf("backwards = %v, want true", out["backwards"])
	}
	if out["target"] != "CO2" {
		t.Errorf("target = %v, want CO2", out["target"])
	}
	if held, is := out["limiting"]; is {
		t.Errorf("limiting = %v, and a plan worked backwards has none: nothing has been put in", held)
	}
	if got := number(t, out, "extent"); !near(got, 0.227226249176) {
		t.Errorf("extent = %v, want 0.227226249176", got)
	}
	if got := number(t, out, "yield"); !near(got, 39.31059556) {
		t.Errorf("yield = %v, want 39.31059556", got)
	}
	reagents, is := out["reagents"].([]any)
	if !is || len(reagents) != 2 {
		t.Fatalf("reagents = %v", out["reagents"])
	}
	for _, one := range reagents {
		entry := one.(map[string]any)
		if entry["excess"] != true {
			t.Errorf("%v is not in excess in a plan worked backwards", entry["formula"])
		}
	}
}

func TestYieldWeighed(t *testing.T) {
	out := ok(t, "POST", "/yield",
		`{"example":"blue-vitriol","amounts":[{"formula":"CuSO4*5H2O","grams":249.68}],`+
			`"weighed":{"formula":"CuSO4","grams":150}}`)
	if out["weighed"] != "CuSO4" {
		t.Fatalf("weighed = %v", out["weighed"])
	}
	if got := number(t, out, "actual"); !near(got, 150) {
		t.Errorf("actual = %v, want 150", got)
	}
	got := number(t, out, "percent")
	if got < 93 || got > 95 {
		t.Errorf("percent = %v, want a yield in the nineties", got)
	}
}

func TestYieldRefuses(t *testing.T) {
	refused(t, "POST", "/yield", `{"example":"rust"}`, http.StatusBadRequest, "nothing to work from")
	refused(t, "POST", "/yield",
		`{"example":"rust","amounts":[{"formula":"Fe","grams":1}],"target":{"formula":"Fe2O3","grams":1}}`,
		http.StatusBadRequest, "not both")
	refused(t, "POST", "/yield", `{"example":"rust","amounts":[{"formula":"Fe2O3","grams":1}]}`,
		http.StatusBadRequest, "is not a reagent of")
	refused(t, "POST", "/yield", `{"example":"rust","target":{"formula":"Fe","grams":1}}`,
		http.StatusBadRequest, "is not a product of")
	refused(t, "POST", "/yield",
		`{"example":"rust","amounts":[{"formula":"Fe","grams":100}],"weighed":{"formula":"H2O","grams":1}}`,
		http.StatusBadRequest, "is not a product of")
}

func TestCheck(t *testing.T) {
	out := ok(t, "POST", "/check", `{"example":"rust"}`)
	if out["sound"] != true {
		t.Fatalf("sound = %v, and the problems are %v", out["sound"], out["problems"])
	}
	checks, is := out["checks"].(map[string]any)
	if !is {
		t.Fatalf("checks = %v", out["checks"])
	}
	for _, name := range []string{"balances", "lowest", "intact", "closes", "agrees"} {
		if checks[name] != true {
			t.Errorf("the %s check came back %v", name, checks[name])
		}
	}
	problems, is := out["problems"].([]any)
	if !is || len(problems) != 0 {
		t.Errorf("problems = %v, want none", out["problems"])
	}
	report, is := out["report"].(string)
	if !is || !strings.Contains(report, "4 Fe + 3 O2 -> 2 Fe2O3") {
		t.Errorf("report = %q", report)
	}
	if !strings.Contains(report, "limiting  Fe") {
		t.Errorf("the report of an example with amounts should name the limiting reagent:\n%s", report)
	}
	plan, is := out["plan"].(map[string]any)
	if !is || plan["limiting"] != "Fe" {
		t.Errorf("plan = %v", out["plan"])
	}
}

func TestCheckAnIonicEquation(t *testing.T) {
	out := ok(t, "POST", "/check", `{"example":"permanganate"}`)
	if out["sound"] != true {
		t.Fatalf("sound = %v, and the problems are %v", out["sound"], out["problems"])
	}
	if out["verified"] != true || out["ionic"] != true {
		t.Errorf("verified = %v and ionic = %v", out["verified"], out["ionic"])
	}
	left, right := number(t, out, "massLeft"), number(t, out, "massRight")
	if !near(left, right) {
		t.Errorf("massLeft = %v and massRight = %v", left, right)
	}
}

func TestCheckAnEquationWithNoAmounts(t *testing.T) {
	out := ok(t, "POST", "/check", `{"equation":"Al + Fe2O3 -> Al2O3 + Fe"}`)
	if out["sound"] != true {
		t.Fatalf("sound = %v, and the problems are %v", out["sound"], out["problems"])
	}
	if _, held := out["plan"]; held {
		t.Errorf("an equation given in the body carries no amounts and so no plan")
	}
	report, is := out["report"].(string)
	if !is || !strings.Contains(report, "2 Al + Fe2O3 -> Al2O3 + 2 Fe") {
		t.Errorf("report = %q", report)
	}
}

func TestMethodsAndBodies(t *testing.T) {
	refused(t, "GET", "/mass", "", http.StatusMethodNotAllowed, "wants a POST")
	refused(t, "POST", "/healthz", `{}`, http.StatusMethodNotAllowed, "wants a GET")
	refused(t, "POST", "/elements", `{}`, http.StatusMethodNotAllowed, "wants a GET")
	refused(t, "POST", "/mass", "   ", http.StatusBadRequest, "wants a JSON body")
	refused(t, "POST", "/mass", `{"formulas":`, http.StatusBadRequest, "not the JSON this route wants")
	refused(t, "POST", "/mass", `{"nosuch":1}`, http.StatusBadRequest, "not the JSON this route wants")
	refused(t, "POST", "/mass", `{}`, http.StatusBadRequest, "give at least one formula")
	refused(t, "POST", "/mass", `{"formulas":["Xx2O"]}`, http.StatusBadRequest, "not an element")
}

func TestNotFound(t *testing.T) {
	status, out := call(t, "GET", "/nosuch", "")
	if status != http.StatusNotFound {
		t.Fatalf("GET /nosuch = %d, want 404", status)
	}
	reason, is := out["error"].(string)
	if !is || !strings.Contains(reason, "is not a route of this tool") {
		t.Errorf("the reason says %q", reason)
	}
	for _, route := range Routes() {
		if !strings.Contains(reason, route) {
			t.Errorf("the reason leaves %s out of the routes it lists", route)
		}
	}
}

func TestRoutesAreAllServed(t *testing.T) {
	for _, route := range Routes() {
		status, out := call(t, "GET", route, "")
		if status == http.StatusNotFound {
			t.Errorf("%s is listed as a route and answers 404: %v", route, out)
		}
	}
}
