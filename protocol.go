package main

import "encoding/json"

// Envelope is the top-level JSON wrapper for all Twilio Media Streams messages.
type Envelope struct {
	Event          string          `json:"event"`
	SequenceNumber string          `json:"sequenceNumber,omitempty"`
	StreamSID      string          `json:"streamSid,omitempty"`
	Protocol       string          `json:"protocol,omitempty"`
	Version        string          `json:"version,omitempty"`
	Start          *StartPayload   `json:"start,omitempty"`
	Media          *MediaPayload   `json:"media,omitempty"`
	Stop           *StopPayload    `json:"stop,omitempty"`
	Mark           *MarkPayload    `json:"mark,omitempty"`
	DTMF           *DTMFPayload    `json:"dtmf,omitempty"`
}

type StartPayload struct {
	StreamSID   string       `json:"streamSid"`
	AccountSID  string       `json:"accountSid"`
	CallSID     string       `json:"callSid"`
	Tracks      []string     `json:"tracks"`
	MediaFormat *MediaFormat `json:"mediaFormat"`
}

type MediaFormat struct {
	Encoding   string `json:"encoding"`
	SampleRate int    `json:"sampleRate"`
	Channels   int    `json:"channels"`
}

type MediaPayload struct {
	Track     string `json:"track"`
	Chunk     string `json:"chunk,omitempty"`
	Timestamp string `json:"timestamp,omitempty"`
	Payload   string `json:"payload"`
}

type StopPayload struct {
	AccountSID string `json:"accountSid"`
	CallSID    string `json:"callSid"`
}

type MarkPayload struct {
	Name string `json:"name"`
}

type DTMFPayload struct {
	Digit    string `json:"digit"`
	Duration int    `json:"duration,omitempty"`
}

func marshalEnvelope(e *Envelope) ([]byte, error) {
	return json.Marshal(e)
}

func unmarshalEnvelope(data []byte) (*Envelope, error) {
	var e Envelope
	if err := json.Unmarshal(data, &e); err != nil {
		return nil, err
	}
	return &e, nil
}
