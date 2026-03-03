//go:build !solution

package hogwarts

func GetCourseList(prereqs map[string][]string) []string {
	order := []string{}
	temporary := make(map[string]bool)
	permanent := make(map[string]bool)

	var visit func(string)
	visit = func(course string) {
		if permanent[course] {
			return
		}
		if temporary[course] {
			panic("there is cycle")
		}
		temporary[course] = true

		for _, prereq := range prereqs[course] {
			visit(prereq)
		}

		permanent[course] = true
		temporary[course] = false

		order = append(order, course)
	}

	for course := range prereqs {
		if !permanent[course] {
			visit(course)
		}
	}

	return order
}
