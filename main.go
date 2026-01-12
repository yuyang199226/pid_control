package main
import (
"fmt"

)

const (
	MAX_RATE    = 10000000 //10 million
	STOPED_RATE = 1
	
)

const CEILING_RATE int64 = 10000000

// 最小比例
const FLOOR_RATE int64 = 1

func main() {

fmt.Println("hello")
var planRate int64 = 2
for i:=0;i<10;i++ {
	pc := NewPIDController(0.1, 0, 0, 1, 1)
	pc.SetGains(0.1,0,0)
	pc.SetSetpoint(1.0)
	ratio := 0.3 + float64(i)/10.0
	output := pc.Compute(ratio)


	planRate += int64(MAX_RATE * output)
	if planRate > CEILING_RATE {
		planRate = CEILING_RATE
	} else if planRate < FLOOR_RATE {
		planRate = FLOOR_RATE
	}
	fmt.Println(ratio, output, planRate, float64(planRate)/float64(MAX_RATE))
}


}
