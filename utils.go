/*
 * Copyright (c) 2018 lærling
 * For details see ./LICENSE
 */

package main

import (
	"errors"
	"os"
	"strings"
)

// sortableStringSlice makes []string sortable. The sorting is case-insensitive.
type sortableStringSlice []string

// implementation of sort.Interface on stringSlice
func (s sortableStringSlice) Len() int {
	return len(s)
}

// implementation of sort.Interface on stringSlice
func (s sortableStringSlice) Less(i, j int) bool {
	return strings.ToLower(s[i]) < strings.ToLower(s[j])
}

// implementation of sort.Interface on stringSlice
func (s sortableStringSlice) Swap(i, j int) {
	tmp := s[i]
	s[i] = s[j]
	s[j] = tmp
}

// getGithubInfo returns the owner and optional branch for a known distribution.
// An empty branch lets Git use the remote's default.
func getGithubInfo(distroName string) (string, string, error) {
	switch distroName {
	case "doom-emacs":
		return "hlissner", "", nil
	case "emacs-live":
		return "overtone", "", nil
	case "prelude":
		return "bbatsov", "", nil
	case "spacemacs":
		return "syl20bnr", "master", nil
	case "ohai-emacs":
		return "bodil", "", nil
	}

	return "", "", errors.New("Could not find Github userName for repository '" + distroName + "'")
}

// makeRepoUrl resolves a distribution name or repository path to a URL,
// local distribution name and optional branch. Explicit URLs keep their default.
func makeRepoUrl(distroUrlOrRepoName string) (string, string, string, error) {
	distroUrl := distroUrlOrRepoName
	slashIndex := strings.Index(distroUrl, "/")
	if slashIndex < 0 {
		userName, branch, err := getGithubInfo(distroUrl)
		if err != nil {
			return "", "", "", err
		}
		return "github.com/" + userName + "/" + distroUrl, distroUrl, branch, nil
	}

	// at this point distroUrl can have the form foo/bar, or domain.tld/foo/bar
	// if distroUrl does not contain dot before slash, assume Github
	dotIndex := strings.Index(distroUrl, ".")
	if dotIndex < 0 || dotIndex > slashIndex {
		distroUrl = "github.com/" + distroUrl
	}

	// at this point distroUrl has the form domain.tld/foo/bar
	// extract name of distro
	distroName := distroUrl[strings.LastIndex(distroUrl, "/")+1:]
	if strings.HasSuffix(distroName, ".git") {
		distroName = distroName[:len(distroName)-4]
	}

	return distroUrl, distroName, "", nil
}

func directoryExists(dirName string) bool {
	dir, err := os.Stat(dirName)
	if err != nil {
		if os.IsNotExist(err) {
			return false
		}
		// fail only if stat failed but file is present
		panic(err)
	}
	// check that it's really a directory, or a symlink pointing to a directory (or to a symlink pointing to... you get the idea)
	if !dir.IsDir() {
		return false
	}
	return true
}

func ensureDirectoryExists(dirName string) error {
	if !directoryExists(dirName) {
		if err := os.Mkdir(dirName, 0755); err != nil {
			return err
		}
	}
	return nil
}

func ensureDirectoryExistsNot(dirName string) error {
	if directoryExists(dirName) {
		if err := os.RemoveAll(dirName); err != nil {
			return err
		}
	}
	return nil
}
