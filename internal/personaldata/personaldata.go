package personaldata

import "fmt"

// Personal хранит имя, вес в килограммах и рост в метрах.
type Personal struct {
	Name   string
	Weight float64
	Height float64
}

// Print выводит имя, вес и рост пользователя.
func (p Personal) Print() {
	fmt.Printf("Имя: %s\n", p.Name)
	fmt.Printf("Вес: %.2f\n", p.Weight)
	fmt.Printf("Рост: %.2f\n", p.Height)
}
