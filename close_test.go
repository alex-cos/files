package files_test

import (
	"errors"
	"testing"

	"github.com/alex-cos/files"
	"github.com/stretchr/testify/assert"
)

// fakeFile is a file whose Close returns err.
type fakeFile struct {
	err    error
	closed bool
}

func (f *fakeFile) Close() error {
	f.closed = true

	return f.err
}

func TestCloseWritten(t *testing.T) {
	t.Parallel()

	errWrite := errors.New("write failed")
	errClose := errors.New("close failed")

	cases := map[string]struct {
		earlier  error
		closing  error
		expected error
	}{
		"success":              {},
		"close failure":        {closing: errClose, expected: errClose},
		"earlier failure":      {earlier: errWrite, expected: errWrite},
		"both failures, first": {earlier: errWrite, closing: errClose, expected: errWrite},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			file := &fakeFile{err: testCase.closing}

			err := files.CloseWritten(file, testCase.earlier)

			assert.True(t, file.closed)
			// The error is returned as it is, so that os.IsNotExist and
			// the like keep working.
			assert.Equal(t, testCase.expected, err)
		})
	}
}
