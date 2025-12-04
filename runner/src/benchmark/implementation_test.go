package benchmark

import (
	"errors"
	"os"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"billion-rows-runner/src/models"
)

// Mock implementations for testing
type mockFileSystem struct {
	dirs    map[string][]mockDirEntry
	files   map[string]bool
	readErr error
	statErr error
}

type mockDirEntry struct {
	name  string
	isDir bool
}

func (m mockDirEntry) Name() string               { return m.name }
func (m mockDirEntry) IsDir() bool                { return m.isDir }
func (m mockDirEntry) Type() os.FileMode          { return 0 }
func (m mockDirEntry) Info() (os.FileInfo, error) { return nil, nil }

func (mfs *mockFileSystem) ReadDir(dirname string) ([]os.DirEntry, error) {
	if mfs.readErr != nil {
		return nil, mfs.readErr
	}
	entries, exists := mfs.dirs[dirname]
	if !exists {
		return nil, errors.New("directory not found")
	}
	result := make([]os.DirEntry, len(entries))
	for i, entry := range entries {
		result[i] = entry
	}
	return result, nil
}

func (mfs *mockFileSystem) Stat(filename string) (os.FileInfo, error) {
	if mfs.statErr != nil {
		return nil, mfs.statErr
	}
	if mfs.files[filename] {
		return nil, nil
	}
	return nil, errors.New("file not found")
}

var _ = Describe("ImplementationService", func() {
	var (
		mockFS *mockFileSystem
		svc    *ImplementationService
	)

	BeforeEach(func() {
		mockFS = &mockFileSystem{
			dirs:  make(map[string][]mockDirEntry),
			files: make(map[string]bool),
		}
		svc = NewImplementationService(mockFS, ".", []string{})
	})

	Describe("Discover", func() {
		Context("when discovering implementations", func() {
			It("should find implementations with Makefiles", func() {
				mockFS.dirs["."] = []mockDirEntry{
					{name: "golang", isDir: true},
					{name: "rust", isDir: true},
					{name: "python", isDir: true},
				}
				mockFS.files["./golang/Makefile"] = true
				mockFS.files["./rust/Makefile"] = true
				mockFS.files["./python/Makefile"] = true

				implementations, err := svc.Discover()

				Expect(err).ToNot(HaveOccurred())
				Expect(implementations).To(HaveLen(3))
				Expect(implementations[0].Name).To(Equal("Golang"))
				Expect(implementations[1].Name).To(Equal("Python"))
				Expect(implementations[2].Name).To(Equal("Rust"))
			})

			It("should filter out specified directories", func() {
				mockFS.dirs["."] = []mockDirEntry{
					{name: "golang", isDir: true},
					{name: "rust", isDir: true},
					{name: "generate", isDir: true},
				}
				mockFS.files["./golang/Makefile"] = true
				mockFS.files["./rust/Makefile"] = true
				mockFS.files["./generate/Makefile"] = true

				svc = NewImplementationService(mockFS, ".", []string{"generate"})
				implementations, err := svc.Discover()

				Expect(err).ToNot(HaveOccurred())
				Expect(implementations).To(HaveLen(2))
				Expect(implementations[0].Name).To(Equal("Golang"))
				Expect(implementations[1].Name).To(Equal("Rust"))
			})

			It("should ignore directories without Makefiles", func() {
				mockFS.dirs["."] = []mockDirEntry{
					{name: "golang", isDir: true},
					{name: "input", isDir: true},
				}
				mockFS.files["./golang/Makefile"] = true

				implementations, err := svc.Discover()

				Expect(err).ToNot(HaveOccurred())
				Expect(implementations).To(HaveLen(1))
				Expect(implementations[0].Name).To(Equal("Golang"))
			})

			It("should ignore non-directory entries", func() {
				mockFS.dirs["."] = []mockDirEntry{
					{name: "golang", isDir: true},
					{name: "file.txt", isDir: false},
				}
				mockFS.files["./golang/Makefile"] = true

				implementations, err := svc.Discover()

				Expect(err).ToNot(HaveOccurred())
				Expect(implementations).To(HaveLen(1))
				Expect(implementations[0].Name).To(Equal("Golang"))
			})

			It("should handle read directory errors", func() {
				mockFS.readErr = errors.New("permission denied")

				implementations, err := svc.Discover()

				Expect(err).To(HaveOccurred())
				Expect(implementations).To(HaveLen(0))
			})

			It("should return empty list when no implementations found", func() {
				mockFS.dirs["."] = []mockDirEntry{}

				implementations, err := svc.Discover()

				Expect(err).ToNot(HaveOccurred())
				Expect(implementations).To(HaveLen(0))
			})
		})
	})

	Describe("contains", func() {
		It("should return true when item is in slice", func() {
			slice := []string{"a", "b", "c"}
			Expect(contains(slice, "b")).To(BeTrue())
		})

		It("should return false when item is not in slice", func() {
			slice := []string{"a", "b", "c"}
			Expect(contains(slice, "d")).To(BeFalse())
		})

		It("should return false for empty slice", func() {
			slice := []string{}
			Expect(contains(slice, "a")).To(BeFalse())
		})
	})
})
