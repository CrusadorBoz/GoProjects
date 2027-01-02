package main
import "fmt"
func add(n int) int {
	if n == 1 {
		return 1
	}
	return n + add(n-1)

}

func main() {
	n := 5
	fmt.Println(add(n))
}