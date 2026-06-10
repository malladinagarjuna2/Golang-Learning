
package main 
import "fmt"
import "time"

type order struct{
	id string
	amount float64
	status string
	createdAt time.Time

}

func(o order) changeStatus( status string){
o.status = status 
}

func main() {
	order := order{
      id: "1234",
	  amount: 100.00,
	  status:"received",

	}
 order.createdAt = time.Now()
 fmt.Println(order.status)

 myOrder2 := order{
	id: "2",
	amount: 100, 
	status: "delivered",
	createdAt: time.Now(),
 }

 myOrder2.status= "paid"
 fmt.Println("Order struct", myOrder2)
	fmt.Println("Order struct", order)
}