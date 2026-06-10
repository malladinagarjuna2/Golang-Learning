package main
import "fmt"
func main() {
// 	nums := []int {1,2,3,4,5}
// 	// for i := 0; i < len(nums); i++ {
//     // fmt.Println(nums[i])
// // }
//  sum := 0
//  for _, num := range nums{
// sum = sum+ num 
//  }
// nums := []int {1,2,3,4}
// for _, num := range nums{
// 	fmt.Println(num, i)
// }


// m: = map[string]string{"fname":"john","lname":"doe"}
// for key, value := range m {
// 	fmt.Println(key, value)
// }

for i,c:= range "golang"{
	fmt.Println(i, string(c))
}

}