package main

import "fmt"

func main() {
	m := make(map[string]string)
	m["name"] = "golang"
	m["area"] = "backend"
	fmt.Println(m["name"])
	fmt.Println(m["area"])

	fmt.Println(m["age"])

	m := make(map[string]int)
	m["age"] = 25
	fmt.Println(m["age"])

	fmt.println(len(m))
	m["age"] = 30
	m["price"] = 50
	delete(m, "price")
	fmt.println(m["age"])
	fmt.println(m["price"])
	delete(m, "age")
	fmt.Println(m)

	m:= map[string]int{"price":40, "phone":3}
	fmt.Println(m)
	k,ok := m["price"]

	if ok {
		fmt.Println("all ok")
	}
     else{
		fmt.Println("not ok")
	 }

	v, ok:= m["age"]
	if ok {
		fmt.Println("all ok")
	} else {
		fmt.Println("not ok")
	}
	m1: map[string]int{"price":40, "phone": 3}
	m1: map[string]int{"price":40, "phone":3}
	fmt.println(map.Equal(m1,m2))

}
