package template_test

import (
	"testing"

	"actflow/internal/model"
	"actflow/internal/template"
)

func TestBuiltinTemplatesAreValidStrictUML(t *testing.T) {
	for _, name := range []string{"", "minimal", "swimlane"} {
		t.Run("tmpl_"+name, func(t *testing.T) {
			raw, err := template.Get(name)
			if err != nil {
				t.Fatalf("Get(%q): %v", name, err)
			}
			d, err := model.ParseYAML([]byte(raw))
			if err != nil {
				t.Fatalf("ParseYAML(%q): %v", name, err)
			}
			res := model.Check(d, true)
			if !res.OK() || len(res.Warnings) != 0 {
				t.Fatalf("template %q failed strict-uml check: errors=%v warnings=%v", name, res.Errors, res.Warnings)
			}
		})
	}
	if _, err := template.Get("unknown"); err == nil {
		t.Fatalf("expected error for unknown template name")
	}
}
