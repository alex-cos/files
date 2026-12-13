package files

// MoveByCopy exposes the fallback of MoveFile, so that it can be tested on a
// system with a single device.
var MoveByCopy = moveByCopy

// CloseWritten exposes closeWritten, as a failing Close cannot be provoked on a
// real file.
var CloseWritten = closeWritten
