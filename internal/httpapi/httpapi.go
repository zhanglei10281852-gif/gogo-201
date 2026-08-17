// Package httpapi is the way into the tool.
//
// It is JSON over HTTP and nothing else: no pages, no templates, no state. Every route
// takes what it needs in the body of a POST or in nothing at all, works the answer out
// and writes it back. A request that will not do is answered with four hundred and a
// reason, because the reason is the useful part: an equation nobody can balance and an
// equation with a bracket left open are both bad requests and the caller needs to know
// which.
//
// The routes follow the order the work is done in: read a formula, balance an equation,
// work out how much of everything, and check the lot.
package httpapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"retort/internal/balance"
	"retort/internal/catalogue"
	"retort/internal/element"
	"retort/internal/formula"
	"retort/internal/reaction"
	"retort/internal/stoich"
)

// MaxBody is the largest request body this tool will read.
const MaxBody = 64 * 1024

// Handler answers with the routes of the tool.
func Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", healthz)
	mux.HandleFunc("/elements", elements)
	mux.HandleFunc("/examples", examples)
	mux.HandleFunc("/mass", mass)
	mux.HandleFunc("/balance", balanced)
	mux.HandleFunc("/yield", yield)
	mux.HandleFunc("/check", check)
	mux.HandleFunc("/", notFound)
	return mux
}

// write puts an answer out as JSON.
func write(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	held, err := json.MarshalIndent(body, "", "  ")
	if err != nil {
		return
	}
	_, _ = w.Write(append(held, '\n'))
}

// fail puts a reason out as JSON with the status that goes with it.
func fail(w http.ResponseWriter, status int, format string, a ...any) {
	write(w, status, map[string]string{"error": fmt.Sprintf(format, a...)})
}

// read takes a JSON body off a POST.
func read(w http.ResponseWriter, r *http.Request, into any) bool {
	if r.Method != http.MethodPost {
		fail(w, http.StatusMethodNotAllowed, "%s wants a POST and this was a %s", r.URL.Path, r.Method)
		return false
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxBody))
	if err != nil {
		fail(w, http.StatusBadRequest, "the request body would not read: %v", err)
		return false
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		fail(w, http.StatusBadRequest, "%s wants a JSON body and this one is empty", r.URL.Path)
		return false
	}
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(into); err != nil {
		fail(w, http.StatusBadRequest, "the request body is not the JSON this route wants: %v", err)
		return false
	}
	return true
}

func onlyGet(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet {
		fail(w, http.StatusMethodNotAllowed, "%s wants a GET and this was a %s", r.URL.Path, r.Method)
		return false
	}
	return true
}

func notFound(w http.ResponseWriter, r *http.Request) {
	fail(w, http.StatusNotFound, "%s is not a route of this tool; the routes are %s",
		r.URL.Path, strings.Join(Routes(), ", "))
}

// Routes lists the routes the tool answers on.
func Routes() []string {
	return []string{"/healthz", "/elements", "/examples", "/mass", "/balance", "/yield", "/check"}
}

func healthz(w http.ResponseWriter, r *http.Request) {
	if !onlyGet(w, r) {
		return
	}
	write(w, http.StatusOK, map[string]any{
		"ok":       true,
		"elements": element.Count(),
		"examples": len(catalogue.Names()),
		"routes":   Routes(),
	})
}

func elements(w http.ResponseWriter, r *http.Request) {
	if !onlyGet(w, r) {
		return
	}
	held := element.All()
	out := make([]map[string]any, 0, len(held))
	for _, one := range held {
		out = append(out, map[string]any{
			"number": one.Number,
			"symbol": one.Symbol,
			"name":   one.Name,
			"weight": one.Weight,
		})
	}
	write(w, http.StatusOK, map[string]any{"count": len(out), "elements": out})
}

func examples(w http.ResponseWriter, r *http.Request) {
	if !onlyGet(w, r) {
		return
	}
	out := make([]map[string]any, 0, len(catalogue.Names()))
	for _, name := range catalogue.Names() {
		held := catalogue.Of(name)
		out = append(out, map[string]any{
			"name":     held.Name,
			"about":    held.About,
			"equation": held.Equation,
			"balances": held.Balances,
		})
	}
	write(w, http.StatusOK, map[string]any{"count": len(out), "examples": out})
}

// massRequest is what /mass takes.
type massRequest struct {
	Formulas []string `json:"formulas"`
}

func mass(w http.ResponseWriter, r *http.Request) {
	var asked massRequest
	if !read(w, r, &asked) {
		return
	}
	if len(asked.Formulas) == 0 {
		fail(w, http.StatusBadRequest, "give at least one formula")
		return
	}
	out := make([]map[string]any, 0, len(asked.Formulas))
	for _, text := range asked.Formulas {
		held, err := formula.Parse(text)
		if err != nil {
			fail(w, http.StatusBadRequest, "%v", err)
			return
		}
		shares := make([]map[string]any, 0, held.Len())
		for _, one := range held.Composition() {
			shares = append(shares, map[string]any{
				"symbol":  one.Symbol,
				"count":   one.N,
				"mass":    one.Mass,
				"percent": one.Percent,
			})
		}
		out = append(out, map[string]any{
			"formula":     held.Text,
			"flat":        held.Canonical(),
			"mass":        held.Mass(),
			"atoms":       held.Atoms(),
			"charge":      held.Charge(),
			"composition": shares,
		})
	}
	write(w, http.StatusOK, map[string]any{"count": len(out), "formulas": out})
}

// balanceRequest is what /balance takes.
type balanceRequest struct {
	Equation string `json:"equation"`
	Example  string `json:"example"`
}

// equationOf answers with the equation a request is about, out of the body or off the
// shelf.
func equationOf(text, example string) (string, error) {
	switch {
	case strings.TrimSpace(text) != "" && strings.TrimSpace(example) != "":
		return "", fmt.Errorf("give either an equation or an example, not both")
	case strings.TrimSpace(text) != "":
		return text, nil
	case strings.TrimSpace(example) != "":
		held := catalogue.Of(example)
		if held == nil {
			return "", fmt.Errorf("there is no example called %q; the examples are %s",
				example, strings.Join(catalogue.Names(), ", "))
		}
		return held.Equation, nil
	default:
		return "", fmt.Errorf("give an equation, or the name of an example")
	}
}

func balanced(w http.ResponseWriter, r *http.Request) {
	var asked balanceRequest
	if !read(w, r, &asked) {
		return
	}
	text, err := equationOf(asked.Equation, asked.Example)
	if err != nil {
		fail(w, http.StatusBadRequest, "%v", err)
		return
	}
	held, err := balance.BalanceText(text)
	if err != nil {
		fail(w, http.StatusBadRequest, "%v", err)
		return
	}
	write(w, http.StatusOK, balanceBody(held))
}

func balanceBody(held *balance.Balanced) map[string]any {
	// The mass on each side is worked out first, because it is what says whether the
	// formulas were read the way they were written.
	left, right := held.SideMass()
	ok, why := held.Check()
	species := make([]map[string]any, 0, held.Len())
	for at, one := range held.Reaction.Species() {
		species = append(species, map[string]any{
			"formula":     one.Text,
			"flat":        one.Formula.Canonical(),
			"side":        one.Side.String(),
			"coefficient": held.Coefficient(at),
			"mass":        one.Formula.Mass(),
			"charge":      one.Formula.Charge(),
		})
	}
	agrees, disagreement := held.Agrees()
	out := map[string]any{
		"written":      held.Reaction.Render(),
		"balanced":     held.Equation(),
		"coefficients": held.Coefficients,
		"elements":     held.Elements,
		"ionic":        held.Ionic,
		"rank":         held.Rank,
		"freedom":      held.Freedom,
		"massLeft":     left,
		"massRight":    right,
		"verified":     ok,
		"species":      species,
		"agrees":       agrees,
	}
	if !ok {
		out["unbalanced"] = why
	}
	if !agrees {
		out["disagreement"] = disagreement
	}
	return out
}

// amountBody is one amount in a /yield request.
type amountBody struct {
	Formula string  `json:"formula"`
	Grams   float64 `json:"grams"`
	Moles   float64 `json:"moles"`
}

// yieldRequest is what /yield takes.
type yieldRequest struct {
	Equation string       `json:"equation"`
	Example  string       `json:"example"`
	Amounts  []amountBody `json:"amounts"`
	Target   *amountBody  `json:"target"`
	Weighed  *amountBody  `json:"weighed"`
}

func yield(w http.ResponseWriter, r *http.Request) {
	var asked yieldRequest
	if !read(w, r, &asked) {
		return
	}
	text, err := equationOf(asked.Equation, asked.Example)
	if err != nil {
		fail(w, http.StatusBadRequest, "%v", err)
		return
	}
	held, err := balance.BalanceText(text)
	if err != nil {
		fail(w, http.StatusBadRequest, "%v", err)
		return
	}
	if asked.Target != nil && len(asked.Amounts) > 0 {
		fail(w, http.StatusBadRequest, "give either amounts of the reagents or a target amount of a product, not both")
		return
	}
	var plan *stoich.Plan
	if asked.Target != nil {
		plan, err = stoich.FromProduct(held, amountOf(*asked.Target))
	} else {
		amounts := make([]stoich.Amount, 0, len(asked.Amounts))
		for _, one := range asked.Amounts {
			amounts = append(amounts, amountOf(one))
		}
		plan, err = stoich.FromReactants(held, amounts)
	}
	if err != nil {
		fail(w, http.StatusBadRequest, "%v", err)
		return
	}
	if asked.Weighed != nil {
		if err := plan.Weigh(amountOf(*asked.Weighed)); err != nil {
			fail(w, http.StatusBadRequest, "%v", err)
			return
		}
	}
	write(w, http.StatusOK, planBody(plan))
}

func amountOf(one amountBody) stoich.Amount {
	return stoich.Amount{Formula: one.Formula, Grams: one.Grams, Moles: one.Moles}
}

func planBody(plan *stoich.Plan) map[string]any {
	reagents := make([]map[string]any, 0, len(plan.Supplied))
	for _, one := range plan.Supplied {
		reagents = append(reagents, map[string]any{
			"formula":     one.Formula,
			"coefficient": one.Coefficient,
			"mass":        one.Mass,
			"moles":       one.Moles,
			"grams":       one.Grams,
			"turns":       one.Turns,
			"excess":      one.Excess,
		})
	}
	products := make([]map[string]any, 0, len(plan.Products))
	for _, one := range plan.Products {
		products = append(products, map[string]any{
			"formula":     one.Formula,
			"coefficient": one.Coefficient,
			"mass":        one.Mass,
			"moles":       one.Moles,
			"grams":       one.Grams,
		})
	}
	leftover := make([]map[string]any, 0, len(plan.Leftover))
	for _, one := range plan.Leftover {
		leftover = append(leftover, map[string]any{
			"formula": one.Formula,
			"moles":   one.Moles,
			"grams":   one.Grams,
		})
	}
	closes, why := plan.Closes()
	out := map[string]any{
		"balanced":  plan.Balanced.Equation(),
		"extent":    plan.Extent,
		"backwards": plan.Backwards,
		"reagents":  reagents,
		"products":  products,
		"leftover":  leftover,
		"consumed":  plan.Consumed(),
		"yield":     plan.Yield(),
		"closes":    closes,
	}
	if !closes {
		out["open"] = why
	}
	if plan.Limiting != nil {
		out["limiting"] = plan.Limiting.Formula
	}
	if plan.Target != "" {
		out["target"] = plan.Target
	}
	if plan.Weighed != "" {
		out["weighed"] = plan.Weighed
		out["actual"] = plan.Actual
		out["percent"] = plan.Percent
	}
	return out
}

// checkRequest is what /check takes.
type checkRequest struct {
	Equation string `json:"equation"`
	Example  string `json:"example"`
}

// check runs an equation through the lot and answers with the self-checks as well as the
// working, which is what a caller uses to satisfy themselves the tool is sound.
func check(w http.ResponseWriter, r *http.Request) {
	var asked checkRequest
	if !read(w, r, &asked) {
		return
	}
	text, err := equationOf(asked.Equation, asked.Example)
	if err != nil {
		fail(w, http.StatusBadRequest, "%v", err)
		return
	}
	parsed, err := reaction.Parse(text)
	if err != nil {
		fail(w, http.StatusBadRequest, "%v", err)
		return
	}
	held, err := balance.Balance(parsed)
	if err != nil {
		fail(w, http.StatusBadRequest, "%v", err)
		return
	}

	problems := []string{}
	note := func(ok bool, why string) {
		if !ok {
			problems = append(problems, why)
		}
	}
	body := balanceBody(held)
	ok, why := held.Check()
	note(ok, "the coefficients do not balance the equation: "+why)
	lowest, whyLowest := held.Lowest()
	note(lowest, "the coefficients are not the smallest whole numbers that balance it: "+whyLowest)
	intact, whyIntact := held.Intact()
	note(intact, "a substance is no longer the substance that was written: "+whyIntact)
	agrees, _ := held.Agrees()

	// And the mass has to close: what a turn of the equation weighs on the left is what
	// it weighs on the right.
	left, right := held.SideMass()
	closed := left > 0 && right > 0 && absDiff(left, right) < 1e-6*left
	note(closed, fmt.Sprintf("the mass does not close: %.6f g on the left and %.6f g on the right",
		left, right))

	body["checks"] = map[string]any{
		"balances": ok,
		"lowest":   lowest,
		"intact":   intact,
		"closes":   closed,
		"agrees":   agrees,
	}
	body["problems"] = problems
	body["sound"] = len(problems) == 0

	// Where the example carries amounts, or a wanted amount of a product to work
	// backwards from, the plan is worked as well and printed, because the printed plan
	// is what a chemist reads.
	if name := strings.TrimSpace(asked.Example); name != "" {
		if entry := catalogue.Of(name); entry != nil {
			var plan *stoich.Plan
			var err error
			switch {
			case len(entry.Amounts) > 0:
				amounts := make([]stoich.Amount, 0, len(entry.Amounts))
				for text, grams := range entry.Amounts {
					amounts = append(amounts, stoich.Amount{Formula: text, Grams: grams})
				}
				plan, err = stoich.FromReactants(held, amounts)
			case strings.TrimSpace(entry.Target) != "":
				plan, err = stoich.FromProduct(held, stoich.Amount{Formula: entry.Target, Grams: entry.Wanted})
			}
			if err != nil {
				fail(w, http.StatusBadRequest, "%v", err)
				return
			}
			if plan != nil {
				if entry.Weighed != "" {
					if err := plan.Weigh(stoich.Amount{Formula: entry.Weighed, Grams: entry.Actual}); err != nil {
						fail(w, http.StatusBadRequest, "%v", err)
						return
					}
				}
				body["plan"] = planBody(plan)
				body["report"] = plan.Render()
			}
		}
	}
	if _, ok := body["report"]; !ok {
		body["report"] = held.Render()
	}
	write(w, http.StatusOK, body)
}

func absDiff(a, b float64) float64 {
	if a > b {
		return a - b
	}
	return b - a
}
