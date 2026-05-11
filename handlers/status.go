package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"secure_module/models"
	"time"
	"runtime"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
)

func GetSystemStatus(w http.ResponseWriter, r *http.Request) {

	path := "/"
	if runtime.GOOS == "windows" {
		path = "C:\\"
	}

	systemStat := models.SystemStatus{}

	cpuPercent, err := cpu.Percent(time.Second, false)
	if err != nil {
		fmt.Println("Error to get cpu percent:", err)
		return
	}

	ramMemory, err := mem.VirtualMemory()
	if err != nil {
		fmt.Println("Error to get ram status:", err)
		return
	}

	diskStat, err := disk.Usage(path)
	if err != nil {
		fmt.Println("Error to get disk status:", err)
		return
	}

	uptime, err := host.Uptime()
	if err != nil {
		fmt.Println("Error to get work time:", err)
		return
	}

	systemStat = models.SystemStatus{
		CpuPercentUsage: cpuPercent[0],
		RamTotalMemory: ramMemory.Total,
		RamMemoryUsage: ramMemory.Used,
		RamPercentUsage: ramMemory.UsedPercent,
		DiskTotalMemory: diskStat.Total,
		DiskMemoryUsage: diskStat.Used,
		DiskPercentUsage: diskStat.UsedPercent,
		Uptime: uptime,
	}	

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(systemStat)
	if err != nil {
		fmt.Println("Error to encode system status:", err)
		return
	}

	fmt.Println("System status has sent!")
}