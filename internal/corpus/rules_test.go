package corpus

import "testing"

func TestPerLanguageTargetKindNamesOnlyLanguagesOfTheContract(t *testing.T) {
	env := &environment{
		languages:   []string{"go", "js"},
		targetKinds: []string{"application", "library"},
	}
	doc := &Expectation{TargetKind: TargetKind{PerLanguage: map[string]string{"go": "application", "js": "library"}}}
	if errs := checkVocabularies(doc, env); len(errs) != 0 {
		t.Errorf("checkVocabularies(go and js kinds) = %v, want none", errs)
	}
	doc.TargetKind.PerLanguage["py"] = "library"
	if errs := checkVocabularies(doc, env); len(errs) != 1 {
		t.Errorf("checkVocabularies(a py kind) = %v, want one refusal", errs)
	}
}
