package measure

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A metric that no constructor made has no name, so its lines would break the page for the rest.
func TestRegister_refusesWhatNoConstructorMade(t *testing.T) {
	r := NewRegistry("app")
	for name, m := range map[string]Metric{
		"Counter": &Counter{}, "Gauge": &Gauge{}, "LabeledCounter": &LabeledCounter{}, "LabeledGauge": &LabeledGauge{},
		"StateSet": &StateSet{}, "Info": &Info{}, "Histogram": &Histogram{}, "LabeledHistogram": &LabeledHistogram{},
		"Collector": &Collector{}, "Desc": &Desc{}, "ErrorsLogged": &ErrorsLogged{},
	} {
		if err := r.Register(m); err == nil || !strings.Contains(err.Error(), "not built") {
			t.Errorf("Register(&%s{}) = %v, want that it was not built", name, err)
		}
	}
	w := httptest.NewRecorder()
	r.Handler()(w, httptest.NewRequest(http.MethodGet, "/metrics", http.NoBody))
	if strings.Contains(w.Body.String(), "app_") {
		t.Errorf("the page has a line of one:\n%s", w.Body)
	}
}
