package preguntale

import (
	"encoding/json"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Evidence holds every number an answer may say: what the tools returned, what the model
// asked them (dates, hours), the owner's question and today's date.
type Evidence struct{ numbers []float64 }

var (
	numberPattern   = regexp.MustCompile(`\d{1,3}(?:,\d{3})+(?:\.\d+)?|\d+(?:\.\d+)?`)
	thousandPattern = regexp.MustCompile(`(\d+(?:\.\d+)?)\s*mil\b`)
)

// constants of everyday arithmetic: days, weeks, minutes, percents and thousands. They may
// be operands of calcular, but never pass as a number of the answer by themselves.
var constants = func() []float64 {
	c := []float64{52, 60, 100, 1000}
	for n := 1; n <= 31; n++ {
		c = append(c, float64(n))
	}
	return c
}()

// UnverifiedOperands lists the numbers of a calculation that no tool and no constant gave.
func (e *Evidence) UnverifiedOperands(expression string) []string {
	withConstants := &Evidence{numbers: append(slices.Clone(e.numbers), constants...)}
	return withConstants.Unverified(expression)
}

func (e *Evidence) AddText(s string) {
	for _, m := range numberPattern.FindAllString(s, -1) {
		if v, err := strconv.ParseFloat(strings.ReplaceAll(m, ",", ""), 64); err == nil {
			e.numbers = append(e.numbers, v)
		}
	}
}

func (e *Evidence) AddJSON(v any) {
	b, _ := json.Marshal(v)
	e.AddText(string(b))
}

// supports accepts the roundings a person writes: 12.34 as 12.3 or 12, 45,231.50 as 45,232.
func (e *Evidence) supports(n, tolerance float64) bool {
	for _, v := range e.numbers {
		if math.Abs(n-v) <= tolerance || n == math.Round(v) || n == math.Round(v*10)/10 {
			return true
		}
	}
	return false
}

// Unverified lists the numbers of an answer that nothing in the evidence supports.
func (e *Evidence) Unverified(answer string) []string {
	var missing []string
	// "45 mil" is about 45,000.
	for _, m := range thousandPattern.FindAllStringSubmatch(answer, -1) {
		v, _ := strconv.ParseFloat(m[1], 64)
		if !e.supports(v*1000, 500) && !e.supports(v, 0) {
			missing = append(missing, m[0])
		}
	}
	for _, m := range numberPattern.FindAllString(thousandPattern.ReplaceAllString(answer, ""), -1) {
		v, err := strconv.ParseFloat(strings.ReplaceAll(m, ",", ""), 64)
		if err == nil && !e.supports(v, 0.005*math.Max(1, math.Abs(v))) {
			missing = append(missing, m)
		}
	}
	return missing
}

// Leaks returns the forbidden strings found in s.
func Leaks(s string, forbidden []string) []string {
	var found []string
	for _, f := range forbidden {
		if f != "" && strings.Contains(s, f) {
			found = append(found, f)
		}
	}
	return found
}
