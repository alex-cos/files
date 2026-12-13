package files

// MoveByCopy exposes the fallback of MoveFile, so that it can be tested on a
// system with a single device.
var MoveByCopy = moveByCopy
