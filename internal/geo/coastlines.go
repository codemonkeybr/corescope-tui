package geo

// Point is a plain lat/lon pair, used for the embedded coastline dataset
// (see coastlines_data.go) rather than client.LatLon so this package stays
// independent of the API client — geo only knows about coordinates and
// pixels, not CoreScope's data model.
type Point struct {
	Lat, Lon float64
}
