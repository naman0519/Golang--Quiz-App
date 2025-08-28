package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"os"
	"time"
)

func problemPuller(fileName string) ([]problem, error) {
	//read all the problems from the quiz.csv
	//1. open the file
	if fObj, err := os.Open(fileName); err == nil {
		//2. wewill create a new reader
		csvR := csv.NewReader(fObj)
		//3. it will need to read the file
		if clines, err := csvR.ReadAll(); err == nil {
			//4. call the parseproblem function
			return parseProblem(clines), nil
		} else {
			return nil, fmt.Errorf("error in reading data in csv format from %s file; %s", fileName, err.Error())
		}
	} else {
		return nil, fmt.Errorf("error in opening %s file; %s", fileName, err.Error())
	}
}

func main() {
	//1. input the name of the file
	fName := flag.String("f", "quiz.csv", "path of csv file")
	//2. set the duration of the timer
	timer := flag.Int("t", 30, "timer for the quiz")
	flag.Parse()
	//3. pull the problems from the file(calling our problem puller func)
	problems, err := problemPuller(*fName)
	//4. handle the error
	if err != nil {
		exit(fmt.Sprintf("something went wrong: %s", err.Error()))
	}
	//5. create a variable to count our correct answer
	correctAns := 0
	//6.using the durationnof the timer we want to initalize the timer
	tObj := time.NewTimer(time.Duration(*timer) * time.Second)
	ansC := make(chan string)

problemLoop:
	for i, p := range problems {
		fmt.Printf("Problem %d: %s= ", i+1, p.q)

		go func() {
			var ans string
			fmt.Scanf("%s", &ans)
			ansC <- ans
		}()

		select {
		case <-tObj.C:
			fmt.Println("\nTime's up!")
			break problemLoop
		case iAns := <-ansC:
			if iAns == p.a {
				correctAns++
			}
		}
	}
	//we will calculate and print out the result
	fmt.Printf("Your result is %d out of %d\n", correctAns, len(problems))
	fmt.Printf("Press Enter to exit...")
	fmt.Scanln()
}

func parseProblem(lines [][]string) []problem {
	// go over the lines and parse them, with the probelm
	r := make([]problem, len(lines))
	for i := 0; i < len(lines); i++ {
		r[i] = problem{q: lines[i][0], a: lines[i][1]}
	}
	return r
}

type problem struct {
	q string
	a string
}

func exit(msg string) {
	fmt.Println(msg)
	os.Exit(1)
}
