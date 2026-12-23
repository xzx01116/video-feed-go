package video

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

// 视频文件最大允许 50 MiB
const MaxFileSize int64 = 50 << 20

var (
	ErrInvalidTitle = errors.New("invalid video title")  // 	视频标题不合法
	ErrFileEmpty    = errors.New("empty video file")     // 	上传文件不能为空
	ErrFileTooLarge = errors.New("video file too large") // 	视频大小不能超过 50MB
	ErrInvalidMP4   = errors.New("invalid mp4 file")     //	仅支持 MP4 格式
)

type Service struct {
	repo       *Repo  // 操作 MySQL 数据库
	storageDir string // 指定视频文件存储目录
}

func NewService(repo *Repo, storageDir string) *Service {
	return &Service{
		repo:       repo,
		storageDir: storageDir,
	}
}

// validateMP4 校验视频文件头
func validateMP4(src io.ReadSeeker) error {
	var header [8]byte
	// 读取文件的前八个字节,从src读取，存到header里面
	if _, err := io.ReadFull(src, header[:]); err != nil {
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return ErrInvalidMP4
		}
		return fmt.Errorf("read video header: %w", err)
	}
	// 判断偏移量 4~7 是否为 ftyp
	if string(header[4:8]) != "ftyp" {
		return ErrInvalidMP4
	}
	// 将读取位置恢复到文件开头
	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("reset video reader: %w", err)
	}
	return nil
}

// saveFile 将上传的视频保存到本地磁盘
func saveFile(src io.Reader, path string, size int64) error {
	// 创建目标文件(Go 标准库提供了一个用于打开或创建文件的函数)
	dst, err := os.OpenFile(
		path,                              // 文件路径
		os.O_WRONLY|os.O_CREATE|os.O_EXCL, // 	打开文件的方式，只写模式，文件不存在就创建，配合 O_CREATE，文件已存在则报错
		0644,                              // 0644 是常见的 Linux 文件权限，表示文件所有者可读写，其他用户可读。
	)
	if err != nil {
		return fmt.Errorf("create video file: %w", err)
	}
	// 流式复制文件
	n, copyErr := io.Copy(dst, src)
	// 关闭目标文件
	closeErr := dst.Close()
	// 检查写入的字节数是否符合预期(避免保存不完整的文件)
	if copyErr == nil && n != size {
		copyErr = io.ErrUnexpectedEOF
	}
	// 写入或关闭失败，删除残留文件
	if copyErr != nil || closeErr != nil {
		removeErr := os.Remove(path)

		return fmt.Errorf(
			"save video file: %w",
			errors.Join(copyErr, closeErr, removeErr),
		)
	}
	return nil
}

// Upload 上传视频
func (s *Service) Upload(accountID uint64, title string, file *multipart.FileHeader) (*Video, error) {
	// 1. 校验标题
	title = strings.TrimSpace(title)
	// 检查字符串是否为合法的 UTF-8 编码,并且是不是长度小于等于128分字符
	if title == "" || !utf8.ValidString(title) || utf8.RuneCountInString(title) > 128 {
		return nil, ErrInvalidTitle
	}
	// 2. 校验文件是否为空
	if file == nil || file.Size <= 0 {
		return nil, ErrFileEmpty
	}
	// 3. 校验文件大小
	if file.Size > MaxFileSize {
		return nil, ErrFileTooLarge
	}
	// 4. 打开上传文件
	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("open uploaded file: %w", err)
	}
	defer src.Close()
	// 5. 校验 MP4 格式
	if err := validateMP4(src); err != nil {
		return nil, err
	}
	// 6. 确保存储目录存在，MkdirAll可以自动帮我们创建目录
	if err := os.MkdirAll(s.storageDir, 0755); err != nil {
		return nil, fmt.Errorf("create storage directory: %w", err)
	}
	// 7. 插入视频记录，获取自增 ID
	v := &Video{
		AccountID: accountID,
		Title:     title,
		Status:    StatusProcessing,
	}
	if err := s.repo.Create(v); err != nil {
		return nil, fmt.Errorf("create video record: %w", err)
	}
	// 8. 根据视频 ID 生成文件名和存储路径
	filename := fmt.Sprintf("%d.mp4", v.ID)
	filePath := filepath.Join(s.storageDir, filename)
	// 9. 保存视频文件，失败时删除数据库占位记录
	if err := saveFile(src, filePath, file.Size); err != nil {
		deleteErr := s.repo.DeleteByID(v.ID)
		return nil, errors.Join(err, deleteErr)
	}

	// 10. 生成视频播放地址
	playURL := "/storage/videos/" + filename // 浏览器访问用的地址,filePath是给os看的
	// 11. 将视频状态更新为已发布
	if err := s.repo.MarkPublished(v.ID, playURL); err != nil {
		return nil, s.compensatePublishFailure(v.ID, filePath, err)
	}
	// 数据库更新成功后，内存中的 v 仍然是旧数据，所以要手动更新，减少一次数据库查询
	v.PlayURL = playURL
	v.Status = StatusPublished

	return v, nil

}

// compensatePublishFailure 视频发布失败时执行补偿
func (s *Service) compensatePublishFailure(id uint64, filePath string, publishErr error) error {
	// 包装原始错误
	publishErr = fmt.Errorf(
		"publish video %d: %w",
		id,
		publishErr,
	)
	// 1. 尝试删除处理中的视频记录
	deleted, err := s.repo.DeleteProcessingByID(id)
	if err != nil {
		return errors.Join(
			publishErr,
			fmt.Errorf("delete processing video: %w", err),
		)
	}
	// 2. 没有删除成功，可能已经发布，保留文件
	if !deleted {
		return publishErr
	}
	// 3. 确认数据库记录已删除，再删除磁盘文件
	if err := os.Remove(filePath); err != nil {
		return errors.Join(
			publishErr,
			fmt.Errorf("remove video file: %w", err),
		)
	}
	return publishErr
}

// P3.5 Service 层。它负责决定返回多少条视频，以及是否还有下一页。
const feedPageSize = 10

type FeedCursor struct {
	CreatedAt time.Time `json:"created_at"`
	ID        uint64    `json:"id"`
}
type FeedPage struct {
	Videos     []Video     `json:"videos"`
	HasMore    bool        `json:"has_more"`
	NextCursor *FeedCursor `json:"next_cursor"`
}

// 拿到一页视频，并告诉前端还能不能继续加载
func (s *Service) ListLatest(cursorTime *time.Time, cursorID uint64) (*FeedPage, error) {
	// 第 11 条用于判断后面还有没有视频
	videos, err := s.repo.ListLatest(cursorTime, cursorID, feedPageSize+1)
	if err != nil {
		return nil, err
	}
	// 判断是否还有下一页，如果能查到第 11 条，代表后面还有
	page := &FeedPage{
		HasMore: len(videos) > feedPageSize,
	}
	// 只保留要展示的 10 条
	if page.HasMore {
		videos = videos[:feedPageSize]
	}
	page.Videos = videos

	if page.HasMore {
		last := videos[len(videos)-1]
		page.NextCursor = &FeedCursor{
			CreatedAt: last.CreatedAt,
			ID:        last.ID,
		}
	}

	return page, nil

}
