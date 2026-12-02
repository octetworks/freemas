package memory

import (
	"testing"

	"github.com/octetworks/smpp"
)

func TestPDUPoolGet(t *testing.T) {
	pdu := NewPDUPool().Get[smpp.SubmitSmPDU](smpp.SubmitSm)

	if pdu.Header.CommandID != smpp.SubmitSm {
		t.Fatalf("Get returned a PDU with command id 0x%08X", pdu.Header.CommandID)
	}

	if pdu.Header.CommandLength != smpp.NewSubmitSmPDU(0, 0, smpp.SubmitSmBody{}).Header.CommandLength {
		t.Fatalf("Get returned a PDU with command length %d", pdu.Header.CommandLength)
	}
}

func TestPDUPoolPut(t *testing.T) {
	pool := NewPDUPool()

	pdu := pool.Get[smpp.SubmitSmPDU](smpp.SubmitSm)
	pdu.Header.SequenceNumber = 42
	pdu.Body.SourceAddr = "source"

	pool.Put(smpp.SubmitSm, pdu)

	got := pool.Get[smpp.SubmitSmPDU](smpp.SubmitSm)

	if got.Header.CommandID != smpp.SubmitSm || got.Header.SequenceNumber != 0 || got.Body.SourceAddr != "" {
		t.Fatalf("Get after Put returned a dirty PDU: %+v", got)
	}
}

func TestPDUPoolUnknownID(t *testing.T) {
	pool := NewPDUPool()

	pdu := pool.Get[smpp.SubmitSmPDU](0)
	pdu.Header.SequenceNumber = 42

	pool.Put(0, pdu)

	if got := pool.Get[smpp.SubmitSmPDU](0); got.Header.SequenceNumber != 0 {
		t.Fatalf("Get returned a dirty PDU of an unpooled id: %+v", got)
	}
}

func TestPDUPoolWrongTypeIsDropped(t *testing.T) {
	pool := NewPDUPool()

	pdu := pool.Get[smpp.SubmitSmPDU](smpp.SubmitSm)
	pdu.Header.SequenceNumber = 42

	pool.Put(smpp.SubmitSmResp, pdu)

	if got := pool.Get[smpp.SubmitSmRespPDU](smpp.SubmitSmResp); got.Header.SequenceNumber != 0 {
		t.Fatalf("Put stored a PDU under a wrong command id: %+v", got)
	}
}
