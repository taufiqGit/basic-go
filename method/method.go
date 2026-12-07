package method

import "fmt"

type User struct {
	Name   string
	Age    int
	Email  string
	Weight int
}

func (u User) SebutNama() string {
	return fmt.Sprintf("Name: %s, Age: %d, Email: %s", u.Name, u.Age, u.Email)
}

func Jupiter() float64 {
	return 99.2
}

type Mandor struct {
	Jeneng    string
	Omah      string
	Kemampuan string
}

func (m Mandor) Mosio() int {
	return len(m.Kemampuan)
}
