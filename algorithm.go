package main

import (
    "atm-system/operations"
    "sort"
)

func SortThree(a *[]int) {
    if len(*a) < 3 { return }
    f, s, t := (*a)[0], (*a)[1], (*a)[2]
    if f > s && s < t && f < t { operations.Swap(*a, "sa")
    } else if f > s && s > t { operations.Swap(*a, "sa"); *a = operations.ReverseRotate(*a, "rra")
    } else if f > s && s < t && f > t { *a = operations.Rotate(*a, "ra")
    } else if f < s && s > t && f < t { operations.Swap(*a, "sa"); *a = operations.Rotate(*a, "ra")
    } else if f < s && s > t && f > t { *a = operations.ReverseRotate(*a, "rra") }
}

func RadixSort(a, b *[]int) {
    size := len(*a)
    sorted := make([]int, size)
    copy(sorted, *a)
    sort.Ints(sorted)

    // Χρήση Map για ταχύτητα O(1) αντί για loop
    rankMap := make(map[int]int)
    for i, v := range sorted {
        rankMap[v] = i
    }

    maxBits := 0
    for ((size - 1) >> maxBits) != 0 { maxBits++ }

    for i := 0; i < maxBits; i++ {
        for j := 0; j < size; j++ {
            // Ελέγχουμε το bit του rank του αριθμού, όχι του ίδιου του αριθμού
            if (rankMap[(*a)[0]] >> i) & 1 == 1 {
                *a = operations.Rotate(*a, "ra")
            } else {
                operations.Push(a, b, "pb")
            }
        }
        for len(*b) > 0 {
            operations.Push(b, a, "pa")
        }
    }
}
