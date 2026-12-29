package imageconvert

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kmulvey/imageconvert/v2/testimages"
	"github.com/kmulvey/path"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConvertImageAVIF(t *testing.T) {
	t.Parallel()

	if _, err := exec.LookPath("avifenc"); err != nil {
		t.Skip("avifenc is not installed")
	}

	dir := t.TempDir()
	input := filepath.Join(dir, "photo with spaces.jpg")
	original, err := testimages.EmbededImages.ReadFile("realjpg.jpg")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(input, original, 0600))
	entry, err := path.NewEntry(input, 0)
	require.NoError(t, err)

	ic := new(ImageConverter)
	WithAVIF()(ic)
	result := ic.convertImage(entry)
	require.NoError(t, result.Error)
	output := filepath.Join(dir, "photo with spaces.avif")
	assert.Equal(t, output, result.ConvertedFileName)
	encoded, err := os.ReadFile(output)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(encoded), 12)
	assert.Equal(t, "ftypavif", string(encoded[4:12]))
	after, err := os.ReadFile(input)
	require.NoError(t, err)
	assert.Equal(t, original, after)

	require.Error(t, ic.convertImage(entry).Error)
	existing, err := os.ReadFile(output)
	require.NoError(t, err)
	assert.Equal(t, encoded, existing)
}

func TestConvertImage(t *testing.T) {
	t.Parallel()

	// setup
	testdir, err := testimages.MakeTestDir()
	assert.NoError(t, err)
	var testImage = filepath.Join(testdir, "testwebp.webp")

	ic, err := New(testImage, "", 0, WithCompression(uint8(90)), WithResize(200, 100, 300, 200))
	assert.NoError(t, err)

	originalFile, err := path.NewEntry(testImage, 0)
	assert.NoError(t, err)

	var cr = ic.convertImage(originalFile)
	assert.NoError(t, cr.Error)
	assert.NoError(t, err)
	assert.True(t, strings.HasSuffix(cr.OriginalFileName, "testwebp.webp"))
	assert.True(t, strings.HasSuffix(cr.ConvertedFileName, "testwebp.jpg"))
	assert.Equal(t, "webp", cr.ImageType)
	assert.True(t, cr.Compressed)
	assert.False(t, cr.Renamed)
	assert.True(t, cr.Resized)

	assert.NoError(t, os.RemoveAll(testdir))
}

/* not sure what the point of the below was

// copy test image into this dir
// we cant use moveImage() because we need to change the extension
from, err := os.Open(filepath.Join(testdir, "realjpg.jpg"))
assert.NoError(t, err)

testImage = filepath.Join(testdir, "realjpg.jpeg")
to, err := os.Create(testImage)
assert.NoError(t, err)

_, err = io.Copy(to, from)
assert.NoError(t, err)

// close from and to before converting
err = from.Close()
assert.NoError(t, err)
err = to.Close()
assert.NoError(t, err)

ic.WithCompression(uint8(90))
ic.WithResize(200, 100, 300, 200)
assert.NoError(t, err)

originalFile, err = path.NewEntry(testImage, 0)
assert.NoError(t, err)

cr = ic.convertImage(originalFile)
assert.NoError(t, cr.Error)
assert.NoError(t, err)
assert.True(t, strings.HasSuffix(cr.OriginalFileName, "realjpg.jpeg"))
assert.True(t, strings.HasSuffix(cr.ConvertedFileName, "realjpg.jpg"))
assert.Equal(t, "jpeg", cr.ImageType)
assert.True(t, cr.Compressed)
assert.True(t, cr.Renamed)
assert.True(t, cr.Resized)

assert.NoError(t, os.RemoveAll(testdir))
*/
