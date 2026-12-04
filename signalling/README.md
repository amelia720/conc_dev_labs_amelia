# Signalling

This lab uses a channel to send a signal between goroutines.

In my code, one goroutine sends a signal and another receives it. The sender waits until the receiver gets the signal.

## Run
From the main project folder, run:

`go run ./signalling`