package generator

import "fmt"

// specSource identifies the package that declares a spec.
type specSource struct {
	compiler Compiler
	place    *Location
}

// Location is the package of a spec in its module.
type Location struct {
	StageLocation
	Root   string // directory of the module
	Module string // path of the module
}

type specLocation = Location

// SetLocation records the package that declares the spec. The first call wins,
// since other packages can only refer to the spec.
func (s *specSource) SetLocation(location Location) {
	if s.place == nil {
		s.place = &location
	}
}

func (s specSource) producerKey() string {
	if s.place == nil {
		return ""
	}
	return s.place.ImportPath
}

func (s specSource) location() (specLocation, error) {
	if s.place == nil {
		return specLocation{}, fmt.Errorf("spec has no location")
	}
	return *s.place, nil
}

func dependencyLocation(ctx stageContext, key string) (stageLocation, bool) {
	if location, ok := ctx.Dependencies[key]; ok {
		return location, true
	}
	for _, location := range ctx.Dependencies {
		if location.ImportPath == key || location.ImportPath == key+"/model" {
			return location, true
		}
	}
	return stageLocation{}, false
}
