package read

type HistoryManager struct {
	history []string
}

func NewHistoryManager() *HistoryManager {
	return &HistoryManager{}
}

func (h *HistoryManager) Save(line string) {
	h.history = append(h.history, line)
}

func (h *HistoryManager) GetHistory() []string {
	return h.history
}
