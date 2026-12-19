package buildcontract_test

import (
	"path/filepath"
	"testing"

	buildcontract "github.com/kubernetes-sigs/mcp-lifecycle-operator/test/build-contract"
)

func TestRepositoryBuildContracts(t *testing.T) {
	for _, problem := range buildcontract.Check(filepath.Join("..", ".."), map[string]string{
		"odh-mcp-lifecycle-module-operator-pull-request":     "Dockerfile.konflux",
		"odh-mcp-lifecycle-module-operator-e2e-pull-request": "test/e2e/Dockerfile",
	}) {
		t.Error(problem)
	}
}
