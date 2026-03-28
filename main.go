package main

import (
    "atm-system/operations"
    "atm-system/utils"
    "os"
)

func main() {
    a, ok := utils.ParseArgs(os.Args[1:])
    if !ok {
        os.Stderr.WriteString("Error\n")
        return
    }
    if len(a) <= 1 || utils.IsSorted(a) {
        return
    }

    var b []int

    // Επιλογή Στρατηγικής
    if len(a) == 2 {
        operations.Swap(a, "sa")
    } else if len(a) == 3 {
        SortThree(&a)
    } else {
        // ΕΔΩ: Ενεργοποιούμε τον Radix
        RadixSort(&a, &b)
    }
}
