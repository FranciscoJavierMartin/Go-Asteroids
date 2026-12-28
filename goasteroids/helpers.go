package goasteroids

import (
	"fmt"
	"image"
	"os"
	"os/user"
	"runtime"
	"strconv"
	"strings"
)

const highScoreFile = "/high-score.txt"

func GetHalfBounds(bounds image.Rectangle) (halfW, halfH float64) {
	halfW = float64(bounds.Dx()) / 2
	halfH = float64(bounds.Dy()) / 2
	return
}

func getHighScore() (int, error) {
	path, err := getFilepath()

	if err != nil {
		return 0, err
	}

	if _, err := os.Stat(path); err != nil {
		if err := os.Mkdir(path, 0750); err != nil {
			return 0, err
		}
	}

	if _, err := os.Stat(path); err != nil {
		err := os.WriteFile(path, []byte("0"), 0750)

		if err != nil {
			return 0, err
		}
	}

	contents, err := os.ReadFile((path))

	if err != nil {
		return 0, err
	}

	score := string(contents)
	score = strings.TrimSpace(score)
	s, err := strconv.Atoi(string(score))

	return s, err
}

func updateHighScore(score int) error {
	path, err := getFilepath()

	if err != nil {
		return err
	}

	s := fmt.Sprintf("%d", score)

	if err := os.WriteFile(path, []byte(s), 0750); err != nil {
		return err
	}

	return nil
}

func getFilepath() (string, error) {
	var path string

	u, err := user.Current()

	if err != nil {
		return "", err
	}

	switch runtime.GOOS {
	case "darwin":
		path = fmt.Sprintf("/Users/%s/Library/Application Support/Go Asteroids/%s", u.Username, highScoreFile)
	case "windows":
		path = fmt.Sprintf("C:\\Users\\%s\\AppData\\%s", u.Username, highScoreFile)
	case "linux":
		path = fmt.Sprintf("%s/.config/go-asteroid/%s", u.HomeDir, highScoreFile)
	default:
		path = fmt.Sprintf("/users/%s/%s", u.Username, highScoreFile)
	}

	return path, nil
}
