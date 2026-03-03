//go:build !solution

package hotelbusiness

type Guest struct {
	CheckInDate  int
	CheckOutDate int
}

type Load struct {
	StartDate  int
	GuestCount int
}

func ComputeLoad(guests []Guest) []Load {
	maxDate := 0
	for _, g := range guests {
		if g.CheckInDate > maxDate {
			maxDate = g.CheckInDate
		}
		if g.CheckOutDate > maxDate {
			maxDate = g.CheckOutDate
		}
	}

	loadChanges := make([]int, maxDate+1)

	for _, g := range guests {
		loadChanges[g.CheckInDate] += 1
		loadChanges[g.CheckOutDate] -= 1
	}

	var result []Load
	numGuests := 0
	for day, change := range loadChanges {
		if change != 0 { //No chnage
			numGuests += change
			result = append(result, Load{StartDate: day, GuestCount: numGuests})
		}
	}

	return result
}
