package lib

import amatica "github.com/nyudlts/go-archivematica"

const VERSION = "v1.0.0-beta0"

var (
	client      *amatica.AMClient
	logLocation = "/mnt/amatica/adoc/logs/"
)
