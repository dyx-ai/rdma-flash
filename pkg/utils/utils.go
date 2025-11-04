package utils

import (
	"LLMDownloader/pkg/consts"
	"bufio"
	"context"
	"errors"
	"fmt"
	"github.com/minio/minio-go/v7"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/sirupsen/logrus"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

var (
	db     *gorm.DB
	dbErr  error
	dbOnce sync.Once
)

var Bucket string

func Shell(cmd string) (string, error) {
	c := exec.Command("bash", "-c", cmd)
	output, err := c.CombinedOutput()
	return string(output), err
}

func GetDB() (*gorm.DB, error) {
	dbOnce.Do(func() {
		db, dbErr = gorm.Open(mysql.Open(consts.MysqlDSN), &gorm.Config{
			NamingStrategy: schema.NamingStrategy{SingularTable: true},
		})
	})

	if dbErr != nil {
		return nil, dbErr
	}

	return db, nil
}

func GetStatViaLogfile(logFile, stat string) bool {
	fi, err := os.Open(logFile)
	if err != nil {
		return false
	}
	defer fi.Close()

	scanner := bufio.NewScanner(fi)
	for scanner.Scan() {
		if strings.Contains(scanner.Text(), stat) {
			return true
		}
	}

	if err = scanner.Err(); err != nil {
		logrus.Error(err.Error())
	}

	return false
}

type MCUtils struct {
	EP      string
	Port    int64
	AK      string
	SK      string
	DataDir string
	Bucket  string
}

func NewMCUtils(ep, ak, sk, dataDir, bucket string, port int64) *MCUtils {
	return &MCUtils{
		EP:      ep,
		Port:    port,
		AK:      ak,
		SK:      sk,
		DataDir: dataDir,
		Bucket:  bucket,
	}
}

func (m *MCUtils) MCPullLLM(llmName string) error {
	subName, logFile := m.GetLogDir(llmName)

	if _, err := os.Stat(logFile); err == nil {
		if _, err = Shell(fmt.Sprintf("cat /dev/null > %s", logFile)); err != nil {
			return errors.New("mc拉取日志清空失败")
		}
	}

	pullCmd := fmt.Sprintf(consts.MCDownloadCmd, m.DataDir, m.Bucket, subName, ".", subName, logFile)
	logrus.WithField("cmd", pullCmd).Info("开始拉取")
	if _, err := Shell(pullCmd); err != nil {
		return errors.New("执行mc拉取模型出现异常")
	}

	return nil
}

func (m *MCUtils) GetLogDir(llmName string) (string, string) {
	split := strings.Split(llmName, "/")
	subName := split[len(split)-1]
	name := strings.Replace(llmName, "/", "_", -1)
	return subName, filepath.Join("/var/log/llm", name+".log")
}

func (m *MCUtils) GetStatViaLogfile(llmName string) bool {
	_, logFile := m.GetLogDir(llmName)
	fi, err := os.Open(logFile)
	if err != nil {
		return false
	}
	defer fi.Close()

	scanner := bufio.NewScanner(fi)
	for scanner.Scan() {
		if strings.Contains(scanner.Text(), consts.LLMPullErr3) {
			return false
		}
		if strings.Contains(scanner.Text(), consts.LLMPullErr4) {
			return false
		}
		if strings.Contains(scanner.Text(), consts.LLMPushStat) {
			return true
		}
	}

	if err = scanner.Err(); err != nil {
		logrus.Error(err.Error())
	}

	return false
}

type Usage struct {
	bucket string
	client *minio.Client
}

func NewUsage(bucket string, client *minio.Client) *Usage {
	return &Usage{
		bucket: bucket,
		client: client,
	}
}

func (u *Usage) GetMinioUsage(llmName string) float64 {
	split := strings.Split(llmName, "/")
	prefix := split[len(split)-1]

	var totalSize int64
	objectCh := u.client.ListObjects(context.Background(), u.bucket, minio.ListObjectsOptions{
		Prefix:    prefix,
		Recursive: true,
	})

	for object := range objectCh {
		totalSize += object.Size
	}

	return u.Round(float64(totalSize) / (1024 * 1024 * 1024))
}

func (u *Usage) GetDiskFreeUsage(path string) (float64, error) {
	usage, err := disk.Usage(path)
	if err != nil {
		return 0, err
	}
	return u.Round(float64(usage.Free) / 1024 / 1024 / 1024), nil
}

func (u *Usage) Round(num float64) float64 {
	return math.Round(num*100) / 100
}
