package report

import (
	"encoding/csv"
	"io"
	"strconv"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
)

func WriteSummary(w io.Writer, summary domain.DailySummary) error {
	c := csv.NewWriter(w)
	rows := [][]string{
		{"day", "total_shipments", "dispatched_shipments", "exception_shipments", "missing_packages", "loaded_packages", "open_packages"},
		{
			summary.Day,
			strconv.Itoa(summary.TotalShipments),
			strconv.Itoa(summary.DispatchedShipments),
			strconv.Itoa(summary.ExceptionShipments),
			strconv.Itoa(summary.MissingPackages),
			strconv.Itoa(summary.LoadedPackages),
			strconv.Itoa(summary.OpenPackages),
		},
	}
	for _, row := range rows {
		if err := c.Write(row); err != nil {
			return err
		}
	}
	c.Flush()
	return c.Error()
}
