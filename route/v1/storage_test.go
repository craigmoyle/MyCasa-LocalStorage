package v1

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/IceWhaleTech/CasaOS-Common/utils/logger"
	"github.com/IceWhaleTech/CasaOS-LocalStorage/model"
	"github.com/IceWhaleTech/CasaOS-LocalStorage/pkg/utils/command/commandtest"
	"github.com/IceWhaleTech/CasaOS-LocalStorage/pkg/validate"
	"github.com/IceWhaleTech/CasaOS-LocalStorage/service"
	"github.com/gin-gonic/gin"
	"github.com/patrickmn/go-cache"
)

func init() { logger.LogInitConsoleOnly() }

type fakeServices struct {
	service.Services
	disk service.DiskService
}

func (f fakeServices) Disk() service.DiskService { return f.disk }

type blockDevice struct{ fs.FileInfo }

func (blockDevice) Mode() fs.FileMode { return fs.ModeDevice | 0o660 }

// harness wires the real handlers to a real disk service whose every external program is faked.
func harness(t *testing.T) (*gin.Engine, *commandtest.Recorder, string) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	root := t.TempDir() + "/mnt"
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	oldLstat, oldRoots, oldMy, oldCache := validate.Lstat, validate.AllowedMountRoots, service.MyService, service.Cache
	validate.AllowedMountRoots = []string{root}
	validate.Lstat = func(p string) (fs.FileInfo, error) {
		if strings.HasPrefix(p, "/dev/") {
			return blockDevice{}, nil
		}
		return os.Lstat(p)
	}
	service.MyService = fakeServices{disk: service.NewDiskService(nil)}
	service.Cache = cache.New(cache.NoExpiration, 0)
	t.Cleanup(func() {
		validate.Lstat, validate.AllowedMountRoots, service.MyService, service.Cache = oldLstat, oldRoots, oldMy, oldCache
	})

	r := commandtest.Install(t)
	r.Reply = func(name string, args []string) ([]byte, error) {
		if name == "lsblk" && len(args) > 4 { // lsblk -O -J -b -- <path>: the device itself
			return commandtest.Lsblk(model.LSBLKModel{Name: "sdc1", Path: args[len(args)-1], Type: "part", UUID: "u1"}), nil
		}
		if name == "lsblk" {
			return commandtest.Lsblk(
				model.LSBLKModel{Name: "sda", Path: "/dev/sda", Type: "disk", Children: []model.LSBLKModel{
					{Name: "sda1", Path: "/dev/sda1", Type: "part", MountPoint: "/boot/efi"},
					{Name: "sda2", Path: "/dev/sda2", Type: "part", MountPoint: "/"},
				}},
				model.LSBLKModel{Name: "sdc", Path: "/dev/sdc", Type: "disk", Children: []model.LSBLKModel{
					{Name: "sdc1", Path: "/dev/sdc1", Type: "part", UUID: "u1"},
				}},
			), nil
		}
		return nil, nil
	}

	e := gin.New()
	e.PUT("/v1/storage", PutFormatStorage)
	e.POST("/v1/storage", PostAddStorage)
	e.DELETE("/v1/storage", DeleteStorage)
	e.DELETE("/v1/disks", DeleteDisksUmount)
	e.DELETE("/v1/disks/usb", DeleteDiskUSB)
	return e, r, root
}

func do(e *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func TestHostileBodiesAreRejectedWithoutRunningAnything(t *testing.T) {
	e, r, root := harness(t)

	devices := []string{
		"/dev/loop9; touch /tmp/pwned", "/dev/sdc1$(id)", "/dev/sdc1`id`", `/dev/sdc1\nreboot`, "/dev/sdc1 && id", "/dev/sdc1 | tee /x",
		"../../etc/passwd", "--option=x", "-rf", "/dev/sdc1 -rf", "/etc/passwd", "/dev/../etc/shadow",
	}
	mounts := []string{
		root + "/x$(touch /tmp/pwned2)", root + "/x;reboot", root + "/../../etc", "/etc", "/", "-rf", root + "/x`id`", root + "/x'y",
	}

	type req struct{ method, url, body string }
	var reqs []req
	for _, d := range devices {
		reqs = append(reqs,
			req{"PUT", "/v1/storage", `{"path":"` + d + `","volume":"` + root + `/ok"}`},
			req{"POST", "/v1/storage", `{"path":"` + d + `","name":"n","format":true}`},
			req{"POST", "/v1/storage", `{"path":"` + d + `","name":"n","format":false}`},
			req{"DELETE", "/v1/storage", `{"path":"` + d + `","volume":"` + root + `/ok"}`},
			req{"DELETE", "/v1/disks", `{"path":"` + d + `"}`},
		)
	}
	for _, m := range mounts {
		reqs = append(reqs,
			req{"PUT", "/v1/storage", `{"path":"/dev/sdc1","volume":"` + m + `"}`},
			req{"DELETE", "/v1/storage", `{"path":"/dev/sdc1","volume":"` + m + `"}`},
			req{"DELETE", "/v1/disks/usb", `{"mount_point":"` + m + `"}`},
		)
	}
	// wrong JSON types used to panic on a type assertion
	reqs = append(reqs,
		req{"POST", "/v1/storage", `{"path":1,"name":"n","format":true}`},
		req{"POST", "/v1/storage", `{"path":"/dev/sdc1","name":"../../etc","format":false}`},
		req{"POST", "/v1/storage", `{"path":"/dev/sdc","name":"x$(touch /tmp/pwned2)","format":false}`},
		req{"POST", "/v1/storage", `{"path":"/dev/sdc","name":"x;reboot","format":true}`},
		req{"POST", "/v1/storage", `{"path":"/dev/sdc1","name":"n"}`},
	)

	for _, q := range reqs {
		rec := do(e, q.method, q.url, q.body)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s %s %s: status %d, want 400 (%s)", q.method, q.url, q.body, rec.Code, rec.Body)
		}
	}
	if m := r.Mutating(); len(m) != 0 {
		t.Fatalf("hostile requests started programs: %q", m)
	}
	if r.Contains("pwned") || r.Contains("reboot") {
		t.Fatalf("payload reached the executor: %q", r.Calls())
	}
}

func TestFormatRefusesSystemDisk(t *testing.T) {
	e, r, root := harness(t)

	for _, dev := range []string{"/dev/sda", "/dev/sda1", "/dev/sda2", "/dev/sdz9"} {
		rec := do(e, "PUT", "/v1/storage", `{"path":"`+dev+`","volume":"`+root+`/x","password":"p"}`)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("format %s: status %d, want 400 (%s)", dev, rec.Code, rec.Body)
		}
	}
	if m := r.Mutating(); len(m) != 0 {
		t.Fatalf("system disk request ran programs: %q", m)
	}
}

// The old handler carried on and mounted after a failed format.
func TestFormatErrorStopsBeforeMount(t *testing.T) {
	e, r, root := harness(t)
	base := r.Reply
	r.Reply = func(name string, args []string) ([]byte, error) {
		if strings.HasPrefix(name, "mkfs") {
			return nil, os.ErrPermission
		}
		return base(name, args)
	}

	done := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		done <- do(e, "PUT", "/v1/storage", `{"path":"/dev/sdc1","volume":"`+root+`/x","password":"p"}`)
	}()
	var rec *httptest.ResponseRecorder
	select {
	case rec = <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("handler did not return after a failed format (it used to carry on and wait for a new UUID)")
	}

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status %d, want 500 (%s)", rec.Code, rec.Body)
	}
	if got := r.Find("mkfs.ext4"); len(got) != 1 {
		t.Fatalf("want one mkfs call, got %q", r.Calls())
	}
	if got := r.Find("/bin/bash"); len(got) != 0 {
		t.Fatalf("mount ran after a failed format: %q", got)
	}
}
