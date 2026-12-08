package contractaudit

import (
	"os"
	"testing"
)

// Every SDK method whose route the captured Swagger marks deprecated must say
// so in its Go doc, so callers see the shutdown before Ozon switches it off.
func TestCurrentSwaggerDeprecatedRoutesAreDocumentedInSDK(t *testing.T) {
	file, err := os.Open("../../ozon/testdata/seller-2026-12-08/operations.json")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	spec, err := LoadOpenAPI(file)
	if err != nil {
		t.Fatal(err)
	}
	client, err := LoadClientOperations("../../ozon")
	if err != nil {
		t.Fatal(err)
	}
	for _, operation := range Compare(client, spec).DeprecatedExact {
		if !operation.GoDeprecated {
			t.Errorf("%s %s (%s, %s) is deprecated by Ozon but its Go doc has no Deprecated: paragraph", operation.Method, operation.Path, operation.GoName, operation.File)
		}
	}
}
