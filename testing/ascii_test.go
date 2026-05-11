package functions

// import (
// 	"testing"
// )

// func TestGenerateASCII_SingleChar(t *testing.T) {
// 	banner, err := LoadBanner("../banner/standard.txt")
// 	if err != nil {
// 		t.Fatalf("failed to load banner: %v", err)
// 	}

// 	result, err := GenerateASCII(banner, "A")
// 	if err != nil {
// 		t.Fatalf("unexpected error: %v", err)
// 	}

// 	if result == "" {
// 		t.Errorf("expected ASCII art, got empty string")
// 	}
// }

// func TestGenerateASCII_A(t *testing.T) {
// 	banner, _ := LoadBanner("../banner/standard.txt")

// 	result, _ := GenerateASCII(banner, "A")

// 	expected :=

// 		`
//     /\
//    /  \
//   / /\ \
//  / ____ \
// /_/    \_\

// `

// 	if result != expected {
// 		t.Errorf("expected:\n%v\ngot:\n%v", expected, result)
// 	}
// }
