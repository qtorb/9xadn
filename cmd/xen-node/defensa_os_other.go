//go:build !linux && !darwin && !windows && !js

package main

func llistaProcessosOS() ([]procesViu, bool) { return nil, true }

func llistaSocketsEscoltaOS() ([]socketLocal, bool) { return nil, true }

func llistaConnexionsOS() ([]socketLocal, bool) { return nil, true }
