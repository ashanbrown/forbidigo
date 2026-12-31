package forbidigo

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseValidPatterns(t *testing.T) {
	for _, tc := range []struct {
		name            string
		ptrn            string
		expectedComment string
		expectedPattern string
		expectedPackage string
	}{
		{
			name: "simple expression, no comment",
			ptrn: `fmt\.Errorf`,
		},
		{
			name: "anchored expression, no comment",
			ptrn: `^fmt\.Errorf$`,
		},
		{
			name:            "contains multiple subexpression, with comment",
			ptrn:            `(f)mt\.Errorf(# a comment)?`,
			expectedComment: "a comment",
		},
		{
			name:            "simple expression with comment",
			ptrn:            `fmt\.Println(# Please don't use this!)?`,
			expectedComment: "Please don't use this!",
		},
		{
			name:            "deeply nested expression with comment",
			ptrn:            `fmt\.Println((((# Please don't use this!))))?`,
			expectedComment: "Please don't use this!",
		},
		{
			name:            "anchored expression with comment",
			ptrn:            `^fmt\.Println(# Please don't use this!)?$`,
			expectedComment: "Please don't use this!",
		},
		{
			name:            "match import",
			ptrn:            `{p: "^fmt\\.Println$"}`,
			expectedPattern: `^fmt\.Println$`,
		},
		{
			name: "match import with YAML",
			ptrn: `{msg: hello world,
p: ^fmt\.Println$
}`,
			expectedComment: "hello world",
			expectedPattern: `^fmt\.Println$`,
		},
		{
			name:            "match import with YAML, no line breaks",
			ptrn:            `{p: ^fmt\.Println$}`,
			expectedPattern: `^fmt\.Println$`,
		},
		{
			name:            "YAML with trailing tab and package restriction",
			ptrn:            "p: ^fmt\\.Println$\t\npkg: ^fmt$",
			expectedPattern: `^fmt\.Println$`,
			expectedPackage: `^fmt$`,
		},
		{
			name: "simple YAML",
			ptrn: `p: ^fmt\.Println$
`,
			expectedPattern: `^fmt\.Println$`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ptrn, err := parse(tc.ptrn)
			require.Nil(t, err)
			expectedPattern := tc.expectedPattern
			if expectedPattern == "" {
				expectedPattern = tc.ptrn
			}
			assert.Equal(t, expectedPattern, ptrn.Pattern.String(), "pattern")
			if tc.expectedPackage == "" {
				assert.Nil(t, ptrn.Package)
			} else {
				assert.Equal(t, tc.expectedPackage, ptrn.Package.String(), "package RE")
			}
			assert.Equal(t, tc.expectedComment, ptrn.Msg, "comment")
		})
	}
}

func TestParseInvalidPatterns(t *testing.T) {
	for _, tc := range []struct {
		name        string
		ptrn        string
		expectedErr string
	}{
		{
			name:        "string: invalid regexp",
			ptrn:        `fmt\`,
			expectedErr: "unable to compile source code pattern `fmt\\`: error parsing regexp: trailing backslash at end of expression: ``",
		},
		{
			name:        "struct: invalid regexp",
			ptrn:        "p: fmt\\\t\n",
			expectedErr: "unable to compile source code pattern `fmt\\`: error parsing regexp: trailing backslash at end of expression: ``",
		},
		{
			name: "invalid struct",
			ptrn: "Foo: bar\n",
			expectedErr: `parsing as JSON or YAML failed: yaml: unmarshal errors:
  line 1: field Foo not found in type forbidigo.pattern`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parse(tc.ptrn)
			require.EqualError(t, err, tc.expectedErr)
		})
	}
}
