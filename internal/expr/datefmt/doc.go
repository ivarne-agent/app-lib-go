// Package datefmt parses and formats dates for the layout expression functions formatDate and compare, the Go
// counterpart of UnicodeDateTimeTokenConverter in Altinn.App.Core.
//
// Parse accepts the subset of ISO 8601 that .NET accepts: a date (2023-03-04), optionally followed by a time with
// minutes, seconds and a fraction of 1 to 9 digits, and an offset (Z or ±hh:mm). It rejects the same values .NET
// rejects, with the same error messages: invalid calendar dates, hour 24, minute or second 60 (no leap seconds),
// offsets beyond ±14:00 and instants outside 0001-01-01..9999-12-31 in the local or the UTC clock. As in .NET, the
// fraction is kept in 100 ns ticks, rounded half to even from the same floating point sum .NET computes, and a
// single trailing "\n" is accepted, because the .NET regex ends with $ and its parser skips trailing white space.
//
// Format writes a date with an LDML pattern (such as "dd.MM.yyyy" or "EEEE d. MMMM"). Like .NET, it splits the
// pattern into runs of one repeated character, formats each known run on its own and copies every other run
// literally; there is no quoting syntax. Month, weekday and era names come from built-in tables for nb (and no),
// nn and en. .NET uses the ICU names of any other culture; this package uses the names of the .NET invariant
// culture (English, era "A.D.") for every other language.
//
// The package has no dependencies beyond the standard library and does not panic on any input.
package datefmt
