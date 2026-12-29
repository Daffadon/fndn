package domain

import (
	"errors"

	"github.com/daffadon/fndn/internal/pkg"
	main_template "github.com/daffadon/fndn/internal/template/main"
)

func InitDependencyInjection(p *Project) error {
	if p.Path != nil {
		folderName := "/cmd/di"
		fileName := folderName + "/container.go"
		var st struct {
			HTTPInit        string
			DBConnection    string
			MQInit          string
			MQInfra         string
			CacheConnection string
			CacheInfra      string
			OSConnection    string
			OSInfra         string
			HasDB           bool
			HasMQ           bool
			HasCache        bool
			HasOS           bool
			ModuleName      string
		}
		var err error
		if st.HTTPInit, err = lookup(diFrameworkInits, "framework", p.Framework); err != nil {
			return err
		}
		if st.DBConnection, err = section(diDBConns, "database", p.Database); err != nil {
			return err
		}
		st.HasDB = p.Database != None
		mq, err := sectionFile(diMQs, "message queue", p.MQ)
		if err != nil {
			return err
		}
		st.MQInfra, st.MQInit = mq[0], mq[1]
		st.HasMQ = p.MQ != None
		cache, err := sectionFile(diCacheConns, "in-memory store", p.InMemory)
		if err != nil {
			return err
		}
		st.CacheConnection, st.CacheInfra = cache[0], cache[1]
		st.HasCache = p.InMemory != None
		os, err := sectionFile(diOSConns, "object storage", p.ObjectStorage)
		if err != nil {
			return err
		}
		st.OSConnection, st.OSInfra = os[0], os[1]
		st.HasOS = p.ObjectStorage != None
		st.ModuleName = p.ModuleName

		template, err := pkg.ParseTemplate(main_template.DITemplate, st)
		if err != nil {
			return err
		}
		if err := pkg.GoFileGenerator(p.Path, folderName, fileName, template); err != nil {
			return err
		}
		return nil
	}
	return errors.New("path is nil")
}

func InitBootStrap(path *string, mn string) error {
	if path != nil {
		folderName := "/cmd/bootstrap"
		fileName := folderName + "/bootstrap.go"
		s := struct {
			ModuleName string
		}{
			ModuleName: mn,
		}
		c, err := pkg.ParseTemplate(main_template.BootStrapTemplate, s)
		if err != nil {
			return err
		}
		if err := pkg.GoFileGenerator(path, folderName, fileName, c); err != nil {
			return err
		}
		return nil
	}
	return errors.New("path is nil")
}

func InitServer(p *Project) error {
	if p.Path != nil {
		folderName := "/cmd/server"
		fileName := folderName + "/server.go"
		c, err := parseHTTPServer(p.Framework, p.Database, p.MQ, p.InMemory, p.ModuleName)
		if err != nil {
			return err
		}
		if err := pkg.GoFileGenerator(p.Path, folderName, fileName, c); err != nil {
			return err
		}
		return nil
	}
	return errors.New("path is nil")
}

func InitMain(path *string, mn string) error {
	if path != nil {
		folderName := "/cmd"
		fileName := folderName + "/main.go"
		s := struct {
			ModuleName string
		}{
			ModuleName: mn,
		}
		c, err := pkg.ParseTemplate(main_template.MainTemplate, s)
		if err != nil {
			return err
		}
		if err := pkg.GoFileGenerator(path, folderName, fileName, c); err != nil {
			return err
		}
		return nil
	}
	return errors.New("path is nil")
}
