package domain

import (
	"fmt"

	"github.com/daffadon/fndn/internal/pkg"
	main_template "github.com/daffadon/fndn/internal/template/main"
	"github.com/daffadon/fndn/internal/types"
)

func parseHTTPServer(fwk, db, mq, cache, moduleName string) (string, error) {
	var t types.HTTPServerParse
	t.ModuleName = moduleName
	t.HasDB = db != types.None
	t.HasMQ = mq != types.None
	t.HasCache = cache != types.None

	fw, ok := frameworkByName[fwk]
	if !ok {
		return "", fmt.Errorf("unknown framework %q", fwk)
	}
	t.FrameworkImport = fw.ServerImport
	t.FrameworkRouter = fw.RouterType
	t.RouterHandler = fw.HandlerExpr
	if fw.RouterImportModule {
		t.RouterImport = moduleName
	}
	if t.HasDB {
		d, ok := databaseByName[db]
		if !ok {
			return "", fmt.Errorf("unknown database %q", db)
		}
		t.DBImport = d.ServerImport
		t.DBInstanceType = d.ServerInstance
		t.DBCloseConnection = d.ServerClose
	}
	if t.HasMQ {
		m, ok := mqByName[mq]
		if !ok {
			return "", fmt.Errorf("unknown message queue %q", mq)
		}
		t.MQImport = m.ServerImport
		t.MQInstance = m.ServerInstance
		t.MQCloseConn = m.ServerClose
	}
	if t.HasCache {
		c, ok := cacheByName[cache]
		if !ok {
			return "", fmt.Errorf("unknown in-memory store %q", cache)
		}
		t.CacheImport = c.ServerImport
		t.CacheInstanceType = c.ServerInstance
		t.CacheCloseConn = c.ServerClose
	}
	return pkg.ParseTemplate(main_template.HTTPServerTemplate, t)
}
