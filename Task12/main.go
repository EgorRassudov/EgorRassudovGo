package main

import "fmt"

type Celsius float64

func (c Celsius) ToFahrenheit() float64 {
	return float64(c)*9/5 + 32
}

func (c *Celsius) Add(d Celsius) {
	*c += d
}

func (c *Celsius) Subtract(d Celsius) {
	*c -= d
}

func (c Celsius) String() string {
	return fmt.Sprintf("%.2f°C", float64(c))
}

func main() {
	var temp float64
	fmt.Scan(&temp)

	celsius := Celsius(temp)

	fmt.Printf("Температура: %s = %.2f°F\n", celsius, celsius.ToFahrenheit())

	celsius.Add(15)
	fmt.Printf("После +15°C: %s\n", celsius)

	celsius.Subtract(5)
	fmt.Printf("После -5°C: %s = %.2f°F\n", celsius, celsius.ToFahrenheit())
}
