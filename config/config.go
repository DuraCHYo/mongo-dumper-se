package config

const (
	DBAuthSource       = "DB_AUTH_SOURCE"
	TargetDBAuthSource = "TARGET_DB_AUTH_SOURCE"
	TargetDBSSLCert    = "TARGET_DB_SSL_CERT"
	TargetDBSSLKey     = "TARGET_DB_SSL_KEY"
	Oplog              = "MONGO_OPLOG"
	RestoreDrop        = "RESTORE_DROP"
	RestoreSourceDB    = "RESTORE_SOURCE_DB"
	MongodumpArgs      = "MONGODUMP_EXTRA_ARGS"
	MongorestoreArgs   = "MONGORESTORE_EXTRA_ARGS"
)

const (
	defaultPort = "27017"
	allName = "all"
)

// Binaries, overridable in tests.
const (
	mongodumpBin    = "mongodump"
	mongorestoreBin = "mongorestore"
)
