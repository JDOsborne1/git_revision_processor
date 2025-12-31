package main

import (
	"fmt"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
)

func main() {
	fmt.Println("Hello Revisions")
	path := "../advent-of-code-2022/.git/"
	repo, _ := git.PlainOpen(path)
	commit_iter, _ := repo.Log(&git.LogOptions{})
	_ = commit_iter.ForEach(func(c *object.Commit) error {
		fmt.Println(c.Message)
		return nil
	})
}
