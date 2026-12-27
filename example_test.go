package versification_test

import (
	"fmt"

	"github.com/coreyhaines31/go-versification"
)

func ExampleMapReference() {
	m, err := versification.MapReference("Mal 4:1", versification.Eng, versification.Hebrew)
	if err != nil {
		panic(err)
	}
	fmt.Println(m.Target)
	// Output: Mal 3:19
}

func ExampleTable_Map() {
	t := versification.NewTable()
	r, err := versification.ParseReference("1 Sam 20:42")
	if err != nil {
		panic(err)
	}
	m, err := t.Map(r, versification.Eng, versification.Hebrew)
	if err != nil {
		panic(err)
	}
	fmt.Println(m.Target, m.OneToMany)
	for _, s := range m.Segments {
		fmt.Println(s.Source, "->", *s.Target, s.Kind)
	}
	// Output:
	// 1 Sam 20:42; 21:1 true
	// 20:42 -> 20:42 partial
	// 20:42 -> 21:1 partial
}
