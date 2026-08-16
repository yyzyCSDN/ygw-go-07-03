package main

import (
	"fmt"

	"example.com/audiowindow"
)

func main() {
	store := &audiowindow.FrameStore{}
	hub := audiowindow.NewHub()
	pipeline, err := audiowindow.NewPipeline(store, hub)
	if err != nil {
		panic(err)
	}
	hub.Subscribe("console-meter", func(frame audiowindow.Frame) {
		fmt.Printf("accepted frame %d with %d samples\n", frame.Sequence, len(frame.Samples))
	})
	for sequence := int64(1); sequence <= 3; sequence++ {
		if err := pipeline.Accept(audiowindow.Frame{Sequence: sequence, Rate: 48000, Samples: []int16{2, -1, 4}}); err != nil {
			panic(err)
		}
	}
	window, err := pipeline.Window(1, 4)
	if err != nil {
		panic(err)
	}
	stats := audiowindow.Summarize(window)
	fmt.Printf("window contains %d frames and %d samples\n", stats.Frames, stats.Samples)
}
