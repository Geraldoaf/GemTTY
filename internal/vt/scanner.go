package vt

import (
	"strconv"
	"strings"
)

type scanState uint8

const (
	scanGround scanState = iota
	scanEsc
	scanCSI
	scanOSC
	scanOSCEsc
	scanAPC
	scanAPCEsc
)

const (
	maxScanOSCBytes = 1024 * 1024
	maxAPCBytes     = 4 * 1024 * 1024
	maxScanCSIBytes = 64
)

// escapeScanner is a lightweight streaming pre-scanner that detects APC
// sequences (Kitty graphics/glyph protocols), OSC sequences (OSC 52 clipboard,
// OSC 8 hyperlinks, custom OSC 1337), and CSI 3 J (erase scrollback) across
// arbitrary chunk boundaries while libghostty-vt handles full VT emulation.
type escapeScanner struct {
	state  scanState
	csiBuf []byte
	oscBuf []byte
	apcBuf []byte
}

func (s *escapeScanner) reset() {
	s.state = scanGround
	s.csiBuf = s.csiBuf[:0]
	s.oscBuf = s.oscBuf[:0]
	s.apcBuf = s.apcBuf[:0]
}

func (s *escapeScanner) feed(t *Terminal, p []byte) {
	for _, b := range p {
		switch s.state {
		case scanGround:
			if b == 0x1b {
				s.state = scanEsc
			}

		case scanEsc:
			switch b {
			case '[':
				s.csiBuf = s.csiBuf[:0]
				s.state = scanCSI
			case ']':
				s.oscBuf = s.oscBuf[:0]
				s.state = scanOSC
			case '_':
				s.apcBuf = s.apcBuf[:0]
				s.state = scanAPC
			case 0x1b:
				s.state = scanEsc
			default:
				s.state = scanGround
			}

		case scanCSI:
			if b == 0x1b {
				s.state = scanEsc
				continue
			}
			if b >= 0x40 && b <= 0x7e {
				if b == 'J' && string(s.csiBuf) == "3" {
					if t.OnClearScrollback != nil {
						t.pendingEvents = append(t.pendingEvents, terminalEvent{kind: eventClearScrollback})
					}
				}
				s.state = scanGround
				continue
			}
			if len(s.csiBuf) < maxScanCSIBytes {
				s.csiBuf = append(s.csiBuf, b)
			}

		case scanOSC:
			switch b {
			case 0x07:
				s.finishOSC(t)
				s.state = scanGround
			case 0x1b:
				s.state = scanOSCEsc
			default:
				if len(s.oscBuf) < maxScanOSCBytes {
					s.oscBuf = append(s.oscBuf, b)
				}
			}

		case scanOSCEsc:
			if b == '\\' {
				s.finishOSC(t)
				s.state = scanGround
			} else if b == 0x1b {
				s.state = scanOSCEsc
			} else {
				s.state = scanGround
			}

		case scanAPC:
			switch b {
			case 0x07:
				s.finishAPC(t)
				s.state = scanGround
			case 0x1b:
				s.state = scanAPCEsc
			default:
				if len(s.apcBuf) < maxAPCBytes {
					s.apcBuf = append(s.apcBuf, b)
				}
			}

		case scanAPCEsc:
			if b == '\\' {
				s.finishAPC(t)
				s.state = scanGround
			} else if b == 0x1b {
				s.state = scanAPCEsc
			} else {
				s.state = scanGround
			}
		}
	}
}

func (s *escapeScanner) finishAPC(t *Terminal) {
	if t.OnAPC == nil || len(s.apcBuf) == 0 {
		return
	}
	cp := make([]byte, len(s.apcBuf))
	copy(cp, s.apcBuf)
	t.pendingEvents = append(t.pendingEvents, terminalEvent{
		kind: eventAPC,
		data: cp,
	})
}

func (s *escapeScanner) finishOSC(t *Terminal) {
	raw := string(s.oscBuf)
	sep := strings.IndexByte(raw, ';')
	if sep < 0 {
		return
	}
	code, err := strconv.Atoi(raw[:sep])
	if err != nil {
		return
	}
	payload := raw[sep+1:]
	switch code {
	case 8:
		// OSC 8 ; params ; uri
		pSep := strings.IndexByte(payload, ';')
		if pSep < 0 {
			return
		}
		uri := payload[pSep+1:]
		if uri == "" {
			t.activeLinkID = 0
		} else {
			t.activeLinkID = t.internLinkLocked(uri)
		}
	default:
		if code != 0 && code != 1 && code != 2 && code != 7 && code != 9 && code != 52 && code != 777 && t.OnOSC != nil {
			t.pendingEvents = append(t.pendingEvents, terminalEvent{
				kind: eventOSC,
				code: code,
				str:  payload,
			})
		}
	}
}
