package main

// mida i posició de la finestra dins un rectangle d'àrea útil.
// Sense syscalls: les proves de Linux i de Windows comparteixen el càlcul.

func collocaFinestra(workL, workT, workR, workB, volW, volH int) (x, y, w, h int) {
	ampleWork := workR - workL
	altWork := workB - workT
	marge := 8
	if ampleWork < 320 || altWork < 240 {
		return workL, workT, volW, volH
	}
	w, h = volW, volH
	if w > ampleWork-marge*2 {
		w = ampleWork - marge*2
	}
	if h > altWork-marge*2 {
		h = altWork - marge*2
	}
	if w < 1 {
		w = ampleWork
	}
	if h < 1 {
		h = altWork
	}
	x = workL + (ampleWork-w)/2
	y = workT + (altWork-h)/2
	if x < workL {
		x = workL
	}
	if y < workT {
		y = workT
	}
	if x+w > workR {
		x = workR - w
	}
	if y+h > workB {
		y = workB - h
	}
	return x, y, w, h
}
