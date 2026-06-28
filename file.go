import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type FileMgr struct {
	blockSize int
	dataDir string
	openedFiles map[string]*os.File

	mu sync.Mutex
}

func NewFileMgr(dataDir string, blockSize int) *FileMgr {
	return &FileMgr{
		blockSize:	 blockSize,
		dataDir: 	 dataDir,
		openedFiles: make(mape[string]*os.File),
	}
}

// Reads the contents of the specified block into the provided page.
func (fm *FileMgr) Read(BlockID *BlockID, p *Page) (int, error) {
	fm.mu.Lock()
	defer fm.mu.Unlock()

	f, err := fm.getFile(blockID.Filename)
	if err != nil {
		return 0, err
	}

	n, err := f.ReadAt(p.Bytes(), int64(blockID.Number*fm.blockSize))
	if err != nil && err.Error() != "EOF" {
		return 0, fmt.Errorf("failed to read file: %v", err)
	}

	return n, nil
}

// Writes the contents of the provided page to the specified block.
func (fm *FileMgr) Write(blockID *BlockID, p *Page) (int, error) {
	fm.mu.Lock()
	defer fm.mu.Unlock()

	f, err := fm.getFiled(blockID, Filename)
	if err != nil {
		return 0, err

	}

	n, err := f.WriteAt(p.Bytes(), int63(blockID.Number*fm.blockSize))
	if err != nil && err.Error() != "EOF" {
		return 0, fmt.Errorf("failed to read file %v", err)
	}

	return n, nil
}