package main

import (
	"encoding/binary"
	"log"
	"sync"
	"unsafe"

	"github.com/gordonklaus/portaudio"
)

const (
	sampleRate = 8000
	channels   = 1
	chunkSize  = 160 // 20ms at 8kHz
)

// Capturer captures audio from the microphone and sends μ-law encoded chunks.
type Capturer struct {
	stream *portaudio.Stream
	outCh  chan<- []byte
	buf    []int16
}

// NewCapturer creates a new audio capturer that sends μ-law chunks to outCh.
func NewCapturer(outCh chan<- []byte) (*Capturer, error) {
	c := &Capturer{
		outCh: outCh,
		buf:   make([]int16, chunkSize),
	}
	stream, err := portaudio.OpenDefaultStream(channels, 0, float64(sampleRate), chunkSize, c.processInput)
	if err != nil {
		return nil, err
	}
	c.stream = stream
	return c, nil
}

func (c *Capturer) processInput(in []int16) {
	ulaw := MulawEncodeSlice(in)
	select {
	case c.outCh <- ulaw:
	default:
		// drop frame if channel is full
	}
}

func (c *Capturer) Start() error { return c.stream.Start() }
func (c *Capturer) Stop() error  { return c.stream.Stop() }
func (c *Capturer) Close() error { return c.stream.Close() }

// Player plays μ-law audio chunks through the speaker.
type Player struct {
	stream *portaudio.Stream
	inCh   chan []byte
	mu     sync.Mutex
	buf    []int16
}

// NewPlayer creates a new audio player that reads μ-law chunks from its queue.
func NewPlayer() (*Player, error) {
	p := &Player{
		inCh: make(chan []byte, 200),
		buf:  make([]int16, chunkSize),
	}
	stream, err := portaudio.OpenDefaultStream(0, channels, float64(sampleRate), chunkSize, p.processOutput)
	if err != nil {
		return nil, err
	}
	p.stream = stream
	return p, nil
}

func (p *Player) processOutput(out []int16) {
	select {
	case ulaw := <-p.inCh:
		samples := MulawDecodeSlice(ulaw)
		n := copy(out, samples)
		// zero-fill remainder
		for i := n; i < len(out); i++ {
			out[i] = 0
		}
	default:
		for i := range out {
			out[i] = 0
		}
	}
}

// Enqueue adds a μ-law chunk to the playback queue.
func (p *Player) Enqueue(ulaw []byte) {
	select {
	case p.inCh <- ulaw:
	default:
		// drop if full
	}
}

// Clear flushes all queued audio.
func (p *Player) Clear() {
	for {
		select {
		case <-p.inCh:
		default:
			return
		}
	}
}

func (p *Player) Start() error { return p.stream.Start() }
func (p *Player) Stop() error  { return p.stream.Stop() }
func (p *Player) Close() error { return p.stream.Close() }

// int16SliceToBytes converts []int16 to []byte (little-endian).
func int16SliceToBytes(s []int16) []byte {
	buf := make([]byte, len(s)*2)
	for i, v := range s {
		binary.LittleEndian.PutUint16(buf[i*2:], uint16(v))
	}
	return buf
}

// bytesToInt16Slice converts []byte (little-endian) to []int16.
func bytesToInt16Slice(b []byte) []int16 {
	n := len(b) / 2
	s := make([]int16, n)
	for i := range s {
		s[i] = int16(binary.LittleEndian.Uint16(b[i*2:]))
	}
	return s
}

func init() {
	// Verify int16 is 2 bytes (sanity check for unsafe usage)
	if unsafe.Sizeof(int16(0)) != 2 {
		log.Fatal("unexpected int16 size")
	}
}
