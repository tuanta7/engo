package realtime

type Board string

const (
	BoardUnspecified Board = "UNSPECIFIED" // Không xác định
	BoardAll         Board = "AL"          // Tất cả bảng
	BoardG1          Board = "G1"          // Lô chẵn
	BoardG3          Board = "G3"          // Board phiên sau giờ (PLO)
	BoardG4          Board = "G4"          // Lô lẻ
	BoardT1          Board = "T1"          // Thỏa thuận lô chẵn 9h-14h45
	BoardT3          Board = "T3"          // Thỏa thuận lô chẵn 14h45-15h
	BoardT4          Board = "T4"          // Thỏa thuận lô lẻ 9h-14h45
	BoardT6          Board = "T6"          // Thỏa thuận lô lẻ 14h45-15h
)

func (b Board) Valid() bool {
	switch b {
	case BoardUnspecified, BoardAll,
		BoardG1, BoardG3, BoardG4,
		BoardT1, BoardT3, BoardT4, BoardT6:
		return true
	default:
		return false
	}
}
