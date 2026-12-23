package internal

import (
	"strings"
	"testing"
	texttemplate "text/template"

	"github.com/nicksnyder/go-i18n/v2/i18n/template"
)

func TestExecute(t *testing.T) {
	tests := []struct {
		template *Template
		parser   template.Parser
		data     interface{}
		result   string
		err      string
		noallocs bool
	}{
		{
			template: &Template{
				Src: "hello",
			},
			result:   "hello",
			noallocs: true,
		},
		{
			template: &Template{
				Src: "hello {{.Noun}}",
			},
			data: map[string]string{
				"Noun": "world",
			},
			result: "hello world",
		},
		{
			template: &Template{
				Src: "hello {{world}}",
			},
			parser: &template.TextParser{
				Funcs: texttemplate.FuncMap{
					"world": func() string {
						return "world"
					},
				},
			},
			result: "hello world",
		},
		{
			template: &Template{
				Src: "hello {{",
			},
			err:      "unclosed action",
			noallocs: true,
		},
	}

	for _, test := range tests {
		t.Run(test.template.Src, func(t *testing.T) {
			if test.parser == nil {
				test.parser = &template.TextParser{}
			}
			result, err := test.template.Execute(test.parser, test.data)
			if actual := str(err); !strings.Contains(str(err), test.err) {
				t.Errorf("expected err %q to contain %q", actual, test.err)
			}
			if result != test.result {
				t.Errorf("expected result %q; got %q", test.result, result)
			}
			allocs := testing.AllocsPerRun(10, func() {
				_, _ = test.template.Execute(test.parser, test.data)
			})
			if test.noallocs && allocs > 0 {
				t.Errorf("expected no allocations; got %f", allocs)
			}
		})
	}
}

func str(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func TestExecuteWithDifferentTextParsers(t *testing.T) {
	tmpl := &Template{Src: "{{.Name}}"}
	data := map[string]string{}
	if _, err := tmpl.Execute(&template.TextParser{}, data); err != nil {
		t.Fatal(err)
	}
	if _, err := tmpl.Execute(&template.TextParser{Option: "missingkey=error"}, data); err == nil {
		t.Error("strict parser ignored the missing key")
	}

	tmpl = &Template{Src: "[[.Name]]"}
	data["Name"] = "Sam"
	custom := &template.TextParser{LeftDelim: "[[", RightDelim: "]]"}
	if got, err := tmpl.Execute(custom, data); err != nil || got != "Sam" {
		t.Fatalf("custom delimiters: got %q, %v", got, err)
	}
	if got, err := tmpl.Execute(&template.TextParser{}, data); err != nil || got != tmpl.Src {
		t.Errorf("default parser reused custom delimiters: got %q, %v", got, err)
	}
}
