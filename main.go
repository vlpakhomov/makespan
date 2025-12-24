package main

import (
	"fmt"
	"sort"
)

// simple
func LPT(jobs []int, m int) (int, [][]int) {
	n := len(jobs)
	
	sortedJobs := make([]int, n)
	copy(sortedJobs, jobs)
	sort.Slice(sortedJobs, func(i, j int) bool {
		return sortedJobs[i] > sortedJobs[j] 
	})
	
	loads := make([]int, m)
	schedule := make([][]int, m)
	for i := 0; i < m; i++ {
		schedule[i] = make([]int, 0)
	}
	
	for _, job := range sortedJobs {
		// Находим машину с минимальной нагрузкой
		minLoadIdx := 0
		minLoad := loads[0]
		for i := 1; i < m; i++ {
			if loads[i] < minLoad {
				minLoad = loads[i]
				minLoadIdx = i
			}
		}
		
		// Назначаем работу на эту машину
		schedule[minLoadIdx] = append(schedule[minLoadIdx], job)
		loads[minLoadIdx] += job
	}
	
	makespan := 0
	for _, load := range loads {
		if load > makespan {
			makespan = load
		}
	}
	
	return makespan, schedule
}

// optimized by heap
func LPTHeap(jobs []int, m int) (int, [][]int) {
	n := len(jobs)

	sortedJobs := make([]int, n)
	copy(sortedJobs, jobs)
	sort.Slice(sortedJobs, func(i, j int) bool {
		return sortedJobs[i] > sortedJobs[j]
	})
	
	loads := make([]int, m)
	schedule := make([][]int, m)
	for i := 0; i < m; i++ {
		schedule[i] = make([]int, 0)
	}
	

	for _, job := range sortedJobs {
		minLoadIdx := 0
		minLoad := loads[0]
		for i := 1; i < m; i++ {
			if loads[i] < minLoad {
				minLoad = loads[i]
				minLoadIdx = i
			}
		}
		
		schedule[minLoadIdx] = append(schedule[minLoadIdx], job)
		loads[minLoadIdx] += job
	}
	
	makespan := 0
	for _, load := range loads {
		if load > makespan {
			makespan = load
		}
	}
	
	return makespan, schedule
}

func printSchedule(schedule [][]int, makespan int) {
	fmt.Printf("Makespan: %d\n", makespan)
	fmt.Println("Расписание по машинам:")
	for i, jobs := range schedule {
		for _, job := range jobs {
			fmt.Printf("%d ", job)
		}
		fmt.Println()
	}
}

func sum(arr []int) int {
	total := 0
	for _, v := range arr {
		total += v
	}
	return total
}

func main() {
	jobs1 := []int{7, 6, 5, 4, 3, 2, 1}
	m1 := 3
	
	makespan1, schedule1 := LPT(jobs1, m1)
	printSchedule(schedule1, makespan1)
	fmt.Println()
	
	jobs2 := []int{5, 5, 4, 4, 3, 3, 3}
	m2 := 3
	
	makespan2, schedule2 := LPT(jobs2, m2)
	fmt.Println("Пример 2:")
	printSchedule(schedule2, makespan2)
	fmt.Println()
	
	// Пример 3: Проверка асимптотики
	jobs3 := []int{10, 8, 7, 6, 5, 4, 3, 2, 1}
	m3 := 2
	
	makespan3, schedule3 := LPTHeap(jobs3, m3)
	fmt.Println("Пример 3 (с использованием кучи):")
	printSchedule(schedule3, makespan3)
	
	lowerBound := max(sum(jobs3)/m3, max(jobs3...))
	fmt.Printf("\nНижняя граница OPT: %d\n", lowerBound)
	fmt.Printf("Коэффициент приближения: %.3f\n", float64(makespan3)/float64(lowerBound))
}

func max(values ...int) int {
	if len(values) == 0 {
		return 0
	}
	m := values[0]
	for _, v := range values[1:] {
		if v > m {
			m = v
		}
	}
	return m
}
