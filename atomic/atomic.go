//Copyright (C) 2024 Dr. Joseph Kehoe

// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

// --------------------------------------------
// Author: Joseph Kehoe (Joseph.Kehoe@setu.ie)
// Created on 30/9/2024
// Modified by: Amelia Hamulewicz (C00296605@setu.ie)
// Date modified: 21/09/2026
// Description:
// Use an atomic variable so multiple go routines can add to the same counter safely.
// --------------------------------------------

// Package main uses an atomic variable so multiple goroutines can safely add to the same counter.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// addsAtomic adds a number to the total and marks wg as done when finished.
func addsAtomic(n int, total *atomic.Int64, wg *sync.WaitGroup) {
	for range n {
		total.Add(1)
	}
	wg.Done() // let waitgroup know we have finished
}

// main starts ten goroutines, waits for them to finish, and prints the shared total.
func main() {

	var total atomic.Int64
	var wg sync.WaitGroup

	// for loop using range option
	for i := range 10 {
		// the waitgroup is used as a barrier
		// initialise it to the number of go routines
		wg.Add(1)
		fmt.Println("go Routine ", i)
		go addsAtomic(1000, &total, &wg)
	}
	wg.Wait() // wait here until everyone (10 go routines) is done
	fmt.Println(total.Load())

}
