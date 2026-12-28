package storage

import (
	"fmt"
	"strings"
	"time"

	"github.com/sangtd05/ocrss/src/storage/model"
	"github.com/sangtd05/ocrss/src/storage/mysql"
	"github.com/sangtd05/ocrss/src/storage/postgres"
	"github.com/sangtd05/ocrss/src/storage/sqlite"
)

type Storage interface {
	Close() error
	CountItems() int
	CreateFeed(params model.CreateFeedParams) *model.Feed
	CreateFolder(title string) *model.Folder
	CreateItems(items []model.Item) bool
	DeleteFeed(feedId int64) bool
	DeleteFolder(folderId int64) bool
	DeleteOldItems()
	FeedStats() []model.FeedStat
	GetFeed(id int64) *model.Feed
	GetFeedState(feedID int64) (*model.FeedState, error)
	GetItem(id int64) *model.Item
	GetSettings() model.Settings
	ListFeedStates() ([]model.FeedState, error)
	ListFeeds() []model.Feed
	ListFolders() []model.Folder
	ListItems(filter model.ItemFilter, limit int, newestFirst bool, withContent bool) []model.Item
	MarkItemsRead(filter model.MarkFilter) bool
	UpdateFeed(feedId int64, params model.UpdateFeedParams) (bool, error)
	UpdateFeedState(feedID int64, params model.UpdateFeedStateParams) (bool, error)
	UpdateFolder(folderId int64, params model.UpdateFolderParams) (bool, error)
	UpdateItem(id int64, params model.UpdateItemParams) bool
	UpdateSettings(params model.UpdateSettingsParams) bool
	WeeklyItemCounts(since time.Time) map[int64]int
	StorageSize() model.StorageStat
}

func New(path string) (Storage, error) {
	if strings.HasPrefix(path, "postgres://") || strings.HasPrefix(path, "postgresql://") {
		return postgres.New(path)
	}
	if strings.HasPrefix(path, "mysql://") || strings.HasPrefix(path, "mariadb://") {
		return mysql.New(path)
	}
	path = strings.TrimPrefix(path, "sqlite://")
	if path == "" {
		return nil, fmt.Errorf("unsupported database url: use mysql://, postgres:// or sqlite://")
	}
	return sqlite.New(path)
}
