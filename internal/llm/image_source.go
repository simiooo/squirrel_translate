package llm

import (
	"bytes"
	"strings"
	"unicode/utf8"
)

const (
	imageSourceOpen       = "<source>"
	imageSourceClose      = "</source>"
	imageTranslationOpen  = "<translation>"
	imageTranslationClose = "</translation>"
)

const (
	sourceStageBody = iota
	sourceStageBeforeTranslation
	sourceStageTranslation
	sourceStageDone
)

// imageSourceParser turns the vision model's tagged answer into ordered
// events. The source block is emitted once it is complete; the translation
// block is streamed as deltas so the existing Markdown renderer can show
// text arriving progressively. A missing <translation> tag falls back to
// plain text instead of hiding the translation.
type imageSourceParser struct {
	emit             Emit
	stage            int
	buffer           []byte
	translationStart bool
	sourceSearch     int
}

func newImageSourceParser(emit Emit) *imageSourceParser {
	return &imageSourceParser{emit: emit}
}

func (p *imageSourceParser) write(text string) {
	if p == nil || text == "" {
		return
	}
	p.buffer = append(p.buffer, text...)
	p.process(false)
}

func (p *imageSourceParser) finish() {
	if p != nil {
		p.process(true)
	}
}

func (p *imageSourceParser) process(final bool) {
	for {
		switch p.stage {
		case sourceStageBody:
			start := max(0, p.sourceSearch-(len(imageSourceClose)-1))
			idx := indexFold(p.buffer[start:], imageSourceClose)
			if idx >= 0 {
				idx += start
				p.emitSource(p.buffer[:idx])
				p.buffer = p.buffer[idx+len(imageSourceClose):]
				p.stage = sourceStageBeforeTranslation
				continue
			}
			p.sourceSearch = len(p.buffer)
			if final {
				p.emitSource(p.buffer)
				p.buffer = nil
				p.stage = sourceStageDone
			}
			return
		case sourceStageBeforeTranslation:
			trimmed := bytes.TrimLeft(p.buffer, " \t\r\n")
			if len(trimmed) == 0 {
				p.buffer = p.buffer[:0]
				if final {
					p.stage = sourceStageDone
				}
				return
			}
			p.buffer = trimmed
			if hasPrefixFold(p.buffer, imageTranslationOpen) {
				p.buffer = p.buffer[len(imageTranslationOpen):]
				p.stage = sourceStageTranslation
				p.translationStart = true
				continue
			}
			if !final && len(p.buffer) < len(imageTranslationOpen) && isPrefixFold(p.buffer, imageTranslationOpen) {
				return
			}
			// The opening tag is missing: stream the remainder as translation.
			p.stage = sourceStageTranslation
			p.translationStart = true
			continue
		case sourceStageTranslation:
			if p.translationStart && len(p.buffer) > 0 {
				p.buffer = bytes.TrimLeft(p.buffer, " \t\r\n")
				if len(p.buffer) == 0 && !final {
					return
				}
				p.translationStart = false
			}
			if len(p.buffer) == 0 {
				if final {
					p.stage = sourceStageDone
				}
				return
			}
			if idx := indexFold(p.buffer, imageTranslationClose); idx >= 0 {
				if idx > 0 {
					p.emit(Event{Kind: "text", Text: string(p.buffer[:idx])})
				}
				p.buffer = nil
				p.stage = sourceStageDone
				return
			}
			if final {
				p.emit(Event{Kind: "text", Text: string(p.buffer)})
				p.buffer = nil
				p.stage = sourceStageDone
				return
			}
			// Keep enough bytes to recognize a closing tag split across chunks.
			keep := len(imageTranslationClose) - 1
			emitLen := len(p.buffer) - keep
			if emitLen <= 0 {
				return
			}
			emitLen = safeRuneCut(p.buffer, emitLen)
			if emitLen <= 0 {
				return
			}
			p.emit(Event{Kind: "text", Text: string(p.buffer[:emitLen])})
			p.buffer = append(p.buffer[:0], p.buffer[emitLen:]...)
			return
		default:
			return
		}
	}
}

func (p *imageSourceParser) emitSource(data []byte) {
	p.emit(Event{Kind: "source", Text: strings.TrimSpace(string(data))})
	p.emit(Event{Kind: "source_end"})
}

// safeRuneCut pulls a byte cut back to a UTF-8 rune boundary so streaming a
// multi-byte character cannot split it across two events.
func safeRuneCut(data []byte, n int) int {
	n = min(n, len(data))
	for n > 0 && n < len(data) && !utf8.RuneStart(data[n]) {
		n--
	}
	return n
}

func hasPrefixFold(data []byte, prefix string) bool {
	return len(data) >= len(prefix) && strings.EqualFold(string(data[:len(prefix)]), prefix)
}

func isPrefixFold(data []byte, prefix string) bool {
	return len(data) < len(prefix) && strings.HasPrefix(strings.ToLower(prefix), strings.ToLower(string(data)))
}

func indexFold(data []byte, tag string) int {
	if tag == "" || len(data) < len(tag) {
		return -1
	}
	for i := 0; i+len(tag) <= len(data); i++ {
		if bytes.EqualFold(data[i:i+len(tag)], []byte(tag)) {
			return i
		}
	}
	return -1
}
