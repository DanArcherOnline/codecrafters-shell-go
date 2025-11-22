package read

type HistoryManager struct {
	history []string
}

//TODO: incorperate file handling and remove file handling from LifeCycle and history command

func NewHistoryManager() *HistoryManager {
	return &HistoryManager{}
}

func (h *HistoryManager) SaveCommand(line string) {
	h.history = append(h.history, line)
}

func (h *HistoryManager) SaveHistory(history []string) {
	h.history = append(h.history, history...)
}

func (h *HistoryManager) GetHistory() []string {
	return h.history
}

func (h *HistoryManager) LoadHistory(history []string) {
	h.history = append(h.history, history...)
}

func (h *HistoryManager) AppendHistory(history []string) {
	h.history = append(history, h.history...)
}
