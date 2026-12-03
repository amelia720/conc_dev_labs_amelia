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
// Group I worked with: Mark Lambert, Dorian Nowacki, Adam Noonan
// Date modifed: 21/09/2026
// Description:
// Uses two channels so all go routines finish Part A before starting Part B.
// --------------------------------------------

// Package main uses two channels to make all goroutines finish Part A before starting Part B.
package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

// WorkWithRendezvous prints Part A, signals that it is done, then waits to print Part B.
func WorkWithRendezvous(wg *sync.WaitGroup, Num int, aArrived chan bool, bArrived chan bool) bool {
	X := time.Duration(rand.IntN(5))
	time.Sleep(X * time.Second)
	fmt.Println("Part A", Num)

	aArrived <- true // Tell main that Part A is finished.
	<-bArrived       // Wait until main allows Part B to start.

	fmt.Println("PartB", Num)
	wg.Done()
	return true
}

// main starts five goroutines and lets them start Part B after all finish Part A.
func main() {
	var wg sync.WaitGroup
	threadCount := 5

	aArrived := make(chan bool)
	bArrived := make(chan bool)

	wg.Add(threadCount)
	for N := range threadCount {
		go WorkWithRendezvous(&wg, N, aArrived, bArrived)
	}

	for range threadCount {
		<-aArrived // Wait for each goroutine to finish Part A.
	}

	for range threadCount {
		bArrived <- true // Allow one goroutine to start Part B.
	}

	wg.Wait()
}
