package execute

import "os"

type ResourceManager struct {
	redirectionFiles []*os.File
	pipeWriters      []*os.File
	pipes            []*os.File
	commandResources []*CommandResources
}

func NewResourceManager() *ResourceManager {
	return &ResourceManager{
		redirectionFiles: make([]*os.File, 0),
		pipeWriters:      make([]*os.File, 0),
		pipes:            make([]*os.File, 0),
		commandResources: make([]*CommandResources, 0),
	}
}

func (rm *ResourceManager) CreateCommandResources(stdin, stdout, stderr *os.File) *CommandResources {
	resources := NewCommandResources(stdin, stdout, stderr)
	rm.commandResources = append(rm.commandResources, resources)
	return resources
}

func (rm *ResourceManager) AddRedirectionFile(file *os.File) {
	rm.redirectionFiles = append(rm.redirectionFiles, file)
}

func (rm *ResourceManager) AddPipeWriter(writer *os.File) {
	rm.pipeWriters = append(rm.pipeWriters, writer)
}

func (rm *ResourceManager) Cleanup() error {
	for _, resources := range rm.commandResources {
		rm.cleanupCommandResources(resources)
	}
	allFiles := append(rm.redirectionFiles, rm.pipeWriters...)
	allFiles = append(allFiles, rm.pipes...)

	var firstErr error
	for _, file := range allFiles {
		if file != nil {
			if err := file.Close(); err != nil && firstErr == nil {
				firstErr = err
			}
		}
	}
	return firstErr
}

func (rm *ResourceManager) cleanupCommandResources(resources *CommandResources) {
	if resources.pipeWriter != nil {
		resources.pipeWriter.Close()
	}
	if resources.pipeReader != nil {
		resources.pipeReader.Close()
	}
	if resources.stdin != nil && resources.stdin != os.Stdin {
		resources.stdin.Close()
	}
}

func (rm *ResourceManager) GetRedirectionFiles() []*os.File {
	return rm.redirectionFiles
}

func (rm *ResourceManager) GetPipeWriters() []*os.File {
	return rm.pipeWriters
}
