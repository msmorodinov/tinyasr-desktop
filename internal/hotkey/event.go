// Package hotkey следит за клавишей или сочетанием, которое держат во время записи.
package hotkey

type Kind int

const (
	Down     Kind = iota // сочетание зажали целиком
	Up                   // отпустили хотя бы одну его клавишу
	Cancel               // пока держали, нажали другую: это был шорткат
	Captured             // режим назначения: пойманное сочетание в Codes
	Click                // пока держали, щёлкнули мышью: курсор мог переехать
)

type Event struct {
	Kind  Kind
	Epoch uint64 // macOS: user input generation at key-down
	Codes []uint16
	Tap   bool // Up: сочетание не держали, а коротко нажали (только Linux)
}
