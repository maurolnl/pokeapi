package main

import (
	"reflect"
	"testing"
)

var red = "\033[31m"
var reset = "\033[0m"

func TestCleanInput(t *testing.T) {
	tests := map[string]struct {
		input string
		want  []string
	}{
		"trim_white_spaces": {
			input: "   hello  world  ",
			want:  []string{"hello", "world"},
		},
		"default": {
			input: "hello world",
			want:  []string{"hello", "world"},
		},
		"lowercase": {
			input: "Charmander Bulbasaur PIKACHU",
			want:  []string{"charmander", "bulbasaur", "pikachu"},
		},
		"empty": {
			input: "",
			want:  []string{},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got := cleanInput(tc.input)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("%sFAIL expected: %#v%s, got: %#v", red, tc.want, reset, got)
			}
		})
	}
}

// func TestCommandMap(t *testing.T) {
// 	tests := map[string]struct {
// 		input []string
// 		want  []string
// 	}{
// 		"default": {
// 			input: []string{""},
// 			want: []string{"canalave-city",
// 				"eterna-city",
// 				"pastoria-city",
// 				"sunyshore-city",
// 				"sinnoh-pokemon-league",
// 				"oreburgh-mine",
// 				"valley-windworks",
// 				"eterna-forest",
// 				"fuego-ironworks",
// 				"mt-coronet",
// 				"great-marsh",
// 				"solaceon-ruins",
// 				"sinnoh-victory-road",
// 				"ravaged-path",
// 				"oreburgh-gate",
// 				"stark-mountain",
// 				"spring-path",
// 				"turnback-cave",
// 				"snowpoint-temple",
// 				"wayward-cave",
// 			},
// 		},
// 	}

// 	for name, tc := range tests {
// 		t.Run(name, func(t *testing.T){
// 			for i := range tc.input {
// 				commandMap()
// 			}
// 		})
// 	}
// }
