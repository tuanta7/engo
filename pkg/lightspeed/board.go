package lightspeed

// BoardID is the exchange board code used in the "tick.{boardId}" channels.
type BoardID string

const (
	BoardUnspecified BoardID = "UNSPECIFIED" // Không xác định
	BoardAll         BoardID = "AL"          // Tất cả bảng
	BoardG1          BoardID = "G1"          // Lô chẵn
	BoardG3          BoardID = "G3"          // Board phiên sau giờ (PLO)
	BoardG4          BoardID = "G4"          // Lô lẻ
	BoardG7          BoardID = "G7"
	BoardT1          BoardID = "T1" // Thỏa thuận lô chẵn 9h-14h45
	BoardT2          BoardID = "T2"
	BoardT3          BoardID = "T3" // Thỏa thuận lô chẵn 14h45-15h
	BoardT4          BoardID = "T4" // Thỏa thuận lô lẻ 9h-14h45
	BoardT6          BoardID = "T6" // Thỏa thuận lô lẻ 14h45-15h
)

func (b BoardID) Valid() bool {
	switch b {
	case BoardUnspecified, BoardAll,
		BoardG1, BoardG3, BoardG4, BoardG7,
		BoardT1, BoardT2, BoardT3, BoardT4, BoardT6:
		return true
	default:
		return false
	}
}
