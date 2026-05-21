package checksum

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
)

const (
	DefaultChunkSize = 8 * 1024 * 1024
)

type ChunkResult struct {
	ChunkIndex int
	Offset     int64
	Length     int64
	MD5        string
	SHA256     string
}

type FileChecksumResult struct {
	Chunks    []ChunkResult
	TotalMD5  string
	TotalSHA256 string
	FileSize  int64
}

type ChecksumWriter struct {
	md5Hasher    hash.Hash
	sha256Hasher hash.Hash
	chunkMD5     hash.Hash
	chunkSHA256  hash.Hash
	chunkSize    int64
	chunkIndex   int
	offset       int64
	chunkOffset  int64
	chunks       []ChunkResult
	totalWritten int64
}

func NewChecksumWriter(chunkSize int64) *ChecksumWriter {
	if chunkSize <= 0 {
		chunkSize = DefaultChunkSize
	}
	return &ChecksumWriter{
		md5Hasher:    md5.New(),
		sha256Hasher: sha256.New(),
		chunkMD5:     md5.New(),
		chunkSHA256:  sha256.New(),
		chunkSize:    chunkSize,
		chunks:       make([]ChunkResult, 0),
	}
}

func (w *ChecksumWriter) Write(p []byte) (n int, err error) {
	n = len(p)
	w.totalWritten += int64(n)

	w.md5Hasher.Write(p)
	w.sha256Hasher.Write(p)

	remaining := int64(n)
	written := int64(0)

	for remaining > 0 {
		spaceInChunk := w.chunkSize - (w.offset - w.chunkOffset)

		if spaceInChunk <= 0 {
			w.finalizeChunk()
			w.chunkOffset = w.offset
			spaceInChunk = w.chunkSize
		}

		toWrite := remaining
		if toWrite > spaceInChunk {
			toWrite = spaceInChunk
		}

		w.chunkMD5.Write(p[written : written+toWrite])
		w.chunkSHA256.Write(p[written : written+toWrite])

		w.offset += toWrite
		written += toWrite
		remaining -= toWrite
	}

	return n, nil
}

func (w *ChecksumWriter) finalizeChunk() {
	md5Sum := hex.EncodeToString(w.chunkMD5.Sum(nil))
	sha256Sum := hex.EncodeToString(w.chunkSHA256.Sum(nil))

	w.chunks = append(w.chunks, ChunkResult{
		ChunkIndex: w.chunkIndex,
		Offset:     w.chunkOffset,
		Length:     w.offset - w.chunkOffset,
		MD5:        md5Sum,
		SHA256:     sha256Sum,
	})

	w.chunkIndex++
	w.chunkMD5.Reset()
	w.chunkSHA256.Reset()
}

func (w *ChecksumWriter) Finish() *FileChecksumResult {
	if w.offset > w.chunkOffset {
		w.finalizeChunk()
	}

	return &FileChecksumResult{
		Chunks:     w.chunks,
		TotalMD5:   hex.EncodeToString(w.md5Hasher.Sum(nil)),
		TotalSHA256: hex.EncodeToString(w.sha256Hasher.Sum(nil)),
		FileSize:   w.totalWritten,
	}
}

type ChecksumReader struct {
	reader       io.Reader
	md5Hasher    hash.Hash
	sha256Hasher hash.Hash
	chunkMD5     hash.Hash
	chunkSHA256  hash.Hash
	chunkSize    int64
	chunkIndex   int
	offset       int64
	chunkOffset  int64
	chunks       []ChunkResult
	totalRead    int64
}

func NewChecksumReader(reader io.Reader, chunkSize int64) *ChecksumReader {
	if chunkSize <= 0 {
		chunkSize = DefaultChunkSize
	}
	return &ChecksumReader{
		reader:       reader,
		md5Hasher:    md5.New(),
		sha256Hasher: sha256.New(),
		chunkMD5:     md5.New(),
		chunkSHA256:  sha256.New(),
		chunkSize:    chunkSize,
		chunks:       make([]ChunkResult, 0),
	}
}

func (r *ChecksumReader) Read(p []byte) (n int, err error) {
	n, err = r.reader.Read(p)
	if n > 0 {
		r.totalRead += int64(n)

		r.md5Hasher.Write(p[:n])
		r.sha256Hasher.Write(p[:n])

		remaining := int64(n)
		written := int64(0)

		for remaining > 0 {
			spaceInChunk := r.chunkSize - (r.offset - r.chunkOffset)

			if spaceInChunk <= 0 {
				r.finalizeChunk()
				r.chunkOffset = r.offset
				spaceInChunk = r.chunkSize
			}

			toWrite := remaining
			if toWrite > spaceInChunk {
				toWrite = spaceInChunk
			}

			r.chunkMD5.Write(p[written : written+toWrite])
			r.chunkSHA256.Write(p[written : written+toWrite])

			r.offset += toWrite
			written += toWrite
			remaining -= toWrite
		}
	}
	return n, err
}

func (r *ChecksumReader) finalizeChunk() {
	md5Sum := hex.EncodeToString(r.chunkMD5.Sum(nil))
	sha256Sum := hex.EncodeToString(r.chunkSHA256.Sum(nil))

	r.chunks = append(r.chunks, ChunkResult{
		ChunkIndex: r.chunkIndex,
		Offset:     r.chunkOffset,
		Length:     r.offset - r.chunkOffset,
		MD5:        md5Sum,
		SHA256:     sha256Sum,
	})

	r.chunkIndex++
	r.chunkMD5.Reset()
	r.chunkSHA256.Reset()
}

func (r *ChecksumReader) Finish() *FileChecksumResult {
	if r.offset > r.chunkOffset {
		r.finalizeChunk()
	}

	return &FileChecksumResult{
		Chunks:     r.chunks,
		TotalMD5:   hex.EncodeToString(r.md5Hasher.Sum(nil)),
		TotalSHA256: hex.EncodeToString(r.sha256Hasher.Sum(nil)),
		FileSize:   r.totalRead,
	}
}

func CalculateFileChecksums(reader io.Reader, chunkSize int64) (*FileChecksumResult, error) {
	cr := NewChecksumReader(reader, chunkSize)
	_, err := io.Copy(io.Discard, cr)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}
	return cr.Finish(), nil
}

func VerifyChunkIntegrity(expected, actual *ChunkResult) bool {
	return expected.MD5 == actual.MD5 && expected.SHA256 == actual.SHA256
}

func VerifyFileIntegrity(expected, actual *FileChecksumResult) bool {
	if expected.TotalMD5 != actual.TotalMD5 {
		return false
	}
	if expected.TotalSHA256 != actual.TotalSHA256 {
		return false
	}
	if len(expected.Chunks) != len(actual.Chunks) {
		return false
	}
	for i := range expected.Chunks {
		if !VerifyChunkIntegrity(&expected.Chunks[i], &actual.Chunks[i]) {
			return false
		}
	}
	return true
}
