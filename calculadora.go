package main

import (
	"bufio"
	"fmt"
	"github.com/expr-lang/expr"
	"os"
	"time"
)

var num int

func main() {
	fmt.Println(`
 ██████  █████  ██       ██████ ██    ██ ██       █████  ██████   ██████  ██████   █████  
██      ██   ██ ██      ██      ██    ██ ██      ██   ██ ██   ██ ██    ██ ██   ██ ██   ██ 
██      ███████ ██      ██      ██    ██ ██      ███████ ██   ██ ██    ██ ██████  ███████ 
██      ██   ██ ██      ██      ██    ██ ██      ██   ██ ██   ██ ██    ██ ██   ██ ██   ██ 
 ██████ ██   ██ ███████  ██████  ██████  ███████ ██   ██ ██████   ██████  ██   ██ ██   ██ `)
	fmt.Print(`
-----------------
| 1 - Iniciar   |
| 0 - Encerrar. |
----------------- 
	`)
	fmt.Print("\nop~> ")
	fmt.Scanln(&num)

	for num == 1 {
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("\nexpressão ~> ")
		text, _ := reader.ReadString('\n')
		calc, _ := expr.Eval(text, nil)

		time.Sleep(400 * time.Millisecond)
		fmt.Println("\n----------------------")
		fmt.Print(" Resultado: ", calc)
		fmt.Println("\n----------------------")
		time.Sleep(600 * time.Millisecond)
		fmt.Print(`
-----------------
| 1 - Continuar |
| 0 - Encerrar. |
----------------- 
		`)
		fmt.Print("\nop~> ")
		fmt.Scanln(&num)
	}
	fmt.Println("\nEncerrando seu programa em...")
	for i := 1; i <= 3; i++ {
		fmt.Println(i)
		time.Sleep(500 * time.Millisecond)
	}

}
