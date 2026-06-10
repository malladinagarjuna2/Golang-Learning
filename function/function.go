package main

import "fmt"

func add(a int, b int) int {
	return a + b
}
func getLanguages()(string, string , string ){
	return "golang","javascript", "python"
}
// func processIt(fn func(a int)int){
// 	fn(1)
// }
func processIt(fn func(a int)int{
	return func(a int) int{
		return 4
	}
}
)
func main() {
//    fn := func
	// lang1, lang2, lang3 := getLanguages()
	// fmt.Println(lang1, lang2, lang3)
	// result := add(3, 5)
	// fmt.Println(result)
	fn := processIt()
}