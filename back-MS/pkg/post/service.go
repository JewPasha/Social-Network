package post

import (
	"backend-microservice/pkg/db"
	"backend-microservice/pkg/utils"
	"database/sql"
	"errors"
	"fmt"
	"mime/multipart"
	"strconv"
)

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{
		db: db,
	}
}

func (s *Service) GetPost(postId int) (post ResponsePost, err error) {
	err = db.Statements["getPostById"].QueryRow(postId).Scan(&post.ID, &post.ParentID, &post.AuthorID, &post.Text, &post.ImagePath, &post.Visibility, &post.CreatedAt, &post.Author)
	return
}

func (s *Service) GetPosts(userID int, parentID int, groupID int, ascending bool) (posts ResponsePosts, err error) {
	if groupID != 0 {
		isMember, _ := isMember(userID, groupID)
		if !isMember {
			return ResponsePosts{}, errors.New("could not confirm membership of the group")
		}
	}
	rows, err := db.Statements["getPosts"].Query(
		sql.Named("parentID", parentID),
		sql.Named("groupID", groupID),
		sql.Named("start", 0),
		sql.Named("limit", 1000),
		sql.Named("ascending", ascending))
	if err != nil {
		if err != sql.ErrNoRows {
			fmt.Println(err)
			return posts, nil
		}
		return
	}

	for rows.Next() {

		var post ResponsePost

		rows.Scan(&post.ID, &post.ParentID, &post.AuthorID, &post.Text, &post.ImagePath, &post.Visibility, &post.CreatedAt, &post.Author, &post.HasChildren)
		fmt.Println(post)
		if AccessToPost(userID, post) {
			posts.Posts = append(posts.Posts, post)
		}
	}
	rows.Close()
	return
}

func (s *Service) Create(post Post, img multipart.File, imgHeader *multipart.FileHeader) (id int, err error) {

	if err = Validate(post); err != nil {
		return
	}
	fmt.Println(post.Visibility)
	id, err = addPostToDb(post)

	if img != nil {
		err = utils.SaveImage(s.db, img, imgHeader, strconv.Itoa(id), "post")
		if err != nil {
			removePostFromDb(id)
			return
		}
	}

	return

}

func (s *Service) GetUserPosts(userID int, profileID int) (posts ResponsePosts, err error) {
	rows, err := db.Statements["getUserPosts"].Query(profileID)
	if err != nil {
		if err != sql.ErrNoRows {
			return posts, nil
		}
		return
	}

	for rows.Next() {

		var post ResponsePost

		rows.Scan(&post.ID, &post.ParentID, &post.AuthorID, &post.Text, &post.ImagePath, &post.Visibility, &post.CreatedAt, &post.Author, &post.HasChildren)

		if AccessToPost(userID, post) {
			posts.Posts = append(posts.Posts, post)
		}
	}
	rows.Close()

	return
}
