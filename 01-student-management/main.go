package main

import (
	"fmt"
)

type Student struct {
	FirstName string
	LastName  string
	Age       int
	Scores    []int
}

func main() {

	students := []Student{
		{
			FirstName: "Adeola",
			LastName:  "Oyedele",
			Age:       22,
			Scores:    []int{51, 75, 69},
		},
		{
			FirstName: "Abdullah",
			LastName:  "Abdulmumeen",
			Age:       27,
			Scores:    []int{63, 53, 55},
		},
		{
			FirstName: "Frances",
			LastName:  "Felix",
			Age:       21,
			Scores:    []int{95, 87, 71},
		},
		{
			FirstName: "Yusuf",
			LastName:  "Sanni",
			Age:       24,
			Scores:    []int{90, 92, 95},
		},
		{
			FirstName: "Chiwendu",
			LastName:  "Okechukwu",
			Age:       22,
			Scores:    []int{45, 23, 30},
		},
	}

	// adeolaAge := studentAge(&students[0].Age)
	// fmt.Println(adeolaAge)

	// updAge := studentAge(&students[0].Age)
	// fmt.Println(updAge)

	fmt.Println("================== Highest Average =====================")

	name, highest := highestAve(students)
	fmt.Println("Name:", name)
	fmt.Printf("Score: ")
	fmt.Printf("%.2f", highest)
	fmt.Println("")

	fmt.Println("=======================================")

	for _, student := range students {
		fmt.Println("=======================================")
		averageScore := calcAverage(student.Scores)
		studentGrade := grade(averageScore)

		fmt.Println(student.FirstName, student.LastName)
		fmt.Println(student.Age)
		fmt.Printf("%.2f", averageScore)
		fmt.Println("")
		fmt.Println(studentGrade)
		if studentGrade == "A" || studentGrade == "B" || studentGrade == "C" || studentGrade == "D" {
			fmt.Println("Pass")
		} else {
			fmt.Println("Fail")
		}

		fmt.Println("=======================================")
	}

	// chiwendu := calcAverage(students[4].Scores)
	// chiwenduGrade := grade(chiwendu)
	// fmt.Printf("%s's average score is %v and her grade is %s!", students[4].FirstName, chiwendu, chiwenduGrade)

	// for _, student := range students {
	// 	fmt.Println(student.FirstName, "Score: ", student.Scores[0])
	// }

	// students[1].Scores = append(students[1].Scores, 95)
	// fmt.Println(students[1].Scores)
	// fmt.Println(students[1].Scores)

}

func calcAverage(scores []int) float64 {
	scoreLen := len(scores)
	var averageScore float64
	var totalScore int

	if scoreLen == 0 {
		return 0
	}

	for _, studentScore := range scores {
		totalScore += studentScore
	}

	averageScore = float64(totalScore) / float64(scoreLen)
	return averageScore
}

func grade(averageScore float64) string {
	// grades := []string{"A", "B", "C", "D", "F"}

	switch {
	case averageScore > 100 || averageScore < 0:
		return "Average score out of bound!"
	case averageScore >= 70:
		return "A"
	case averageScore >= 60:
		return "B"
	case averageScore >= 50:
		return "C"
	case averageScore >= 45:
		return "D"
	default:
		return "F"
	}
}

func studentAge(age *int) int {
	*age = *age + 1

	return *age
}

func highestAve(students []Student) (string, float64) {
	var highestAverage float64
	var studentName string

	for _, student := range students {
		studentAve := calcAverage(student.Scores)

		if studentAve > highestAverage {
			highestAverage = studentAve
			studentName = student.FirstName + " " + student.LastName
		}
	}

	return studentName, highestAverage
}
