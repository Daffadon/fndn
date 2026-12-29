package domain

import (
	"testing"

	"github.com/daffadon/fndn/internal/types"
)

func TestRegistryMapsComplete(t *testing.T) {
	for _, s := range frameworkSpecs {
		if frameworkTemplates[s.Name] == "" || todoHandlerTemplates[s.Name] == "" || httpHandlerTemplates[s.Name] == "" {
			t.Errorf("framework %s missing templates", s.Name)
		}
		if diFrameworkInits[s.Name] == "" || frameworkDetectSymbols[s.DetectSymbol] != s.Name {
			t.Errorf("framework %s missing DI or detect metadata", s.Name)
		}
	}
	for _, s := range databaseSpecs {
		if databaseTemplates[s.Name] == "" || yamlDBConfigs[s.Name] == "" || dockerDBTemplates[s.Name] == "" ||
			diDBConns[s.Name] == "" || querierTemplates[s.Name] == "" || databaseDetectSymbols[s.DetectSymbol] != s.Name {
			t.Errorf("database %s missing registry data", s.Name)
		}
	}
	for _, s := range mqSpecs {
		if mqTemplates[s.Name] == "" || yamlMQConfigs[s.Name][0] == "" || diMQs[s.Name][0] == "" ||
			mqInfraFiles[s.Name][0] == "" || mqDetectSymbols[s.DetectSymbol] != s.Name {
			t.Errorf("mq %s missing registry data", s.Name)
		}
	}
	for _, s := range cacheSpecs {
		if cacheTemplates[s.Name] == "" || yamlCacheConfigs[s.Name] == "" || diCacheConns[s.Name][0] == "" ||
			inMemoryInfraFiles[s.Name][0] == "" || cacheDetectSymbols[s.DetectSymbol] != s.Name {
			t.Errorf("cache %s missing registry data", s.Name)
		}
	}
	for _, s := range storageSpecs {
		if objectStorageTemplates[s.Name] == "" || yamlOSConfigs[s.Name] == "" || diOSConns[s.Name][0] == "" ||
			objectStorageInfraFiles[s.Name][0] == "" || storageDetectSymbols[s.DetectSymbol] != s.Name {
			t.Errorf("storage %s missing registry data", s.Name)
		}
	}
}

func TestValidateProject(t *testing.T) {
	valid := &Project{Framework: "gin", Database: "postgresql", MQ: "nats", InMemory: "redis", ObjectStorage: "rustfs"}
	if err := ValidateProject(valid); err != nil {
		t.Fatalf("valid project failed: %v", err)
	}
	allNone := &Project{Framework: "gin", Database: types.None, MQ: types.None, InMemory: types.None, ObjectStorage: types.None}
	if err := ValidateProject(allNone); err != nil {
		t.Fatalf("all-none project failed: %v", err)
	}
	invalid := []*Project{
		{Framework: "bogus", Database: "postgresql"},
		{Framework: "gin", Database: "bogus"},
		{Framework: "gin", Database: None, MQ: "bogus"},
		{Framework: "gin", Database: None, MQ: None, InMemory: "bogus"},
		{Framework: "gin", Database: None, MQ: None, InMemory: None, ObjectStorage: "bogus"},
	}
	for _, p := range invalid {
		if err := ValidateProject(p); err == nil {
			t.Errorf("ValidateProject(%+v) = nil, want error", p)
		}
	}
}
