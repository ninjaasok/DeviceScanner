package model

// Package model defines the domain data structures for DeviceScanner hardware information.
// All types are pure data structs with no external dependencies. The SystemReport struct
// is the aggregate root containing all hardware categories. Fields use the Field[T] generic
// type for graceful availability tracking — when data is unavailable or requires elevated
// permissions, the Status field indicates why rather than crashing or returning empty strings.