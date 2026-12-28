// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package buildinfo

// Version is the released semantic version of the application.
// It is bumped automatically by release-please on every release.
//
// dutctl and dutagent compare it over the Dutctl-Version header, so a change
// that breaks the protocol between them is a breaking change: two protocols
// must never ship under one version (see ADR-0041).
const Version = "1.0.0-beta.2" // x-release-please-version
