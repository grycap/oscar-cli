/*
Copyright (C) GRyCAP - I3M - UPV

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"github.com/goccy/go-yaml"
	"github.com/grycap/oscar-cli/v2/pkg/cluster"
	"github.com/grycap/oscar/v4/pkg/types"
)

const servicesPath = "/system/services"
const runPath = "/run"
const jobPath = "/job"
const runServiceTimeoutSeconds = 300

// FDL represents a Functions Definition Language file
type FDL struct {
	Functions struct {
		Oscar []map[string]*types.Service `json:"oscar" binding:"required"`
	} `json:"functions" binding:"required"`
	StorageProviders *types.StorageProviders  `json:"storage_providers,omitempty"`
	Clusters         map[string]types.Cluster `json:"clusters,omitempty"`
	// Source is the original document for a readable preview; never sent to OSCAR.
	Source []byte `json:"-" yaml:"-"`
}

// ReadFDL reads the content of FDL file and returns a valid FDL struct with the scripts and StorageProviders embedded into the services
func ReadFDL(path string) (fdl *FDL, err error) {
	fdl = &FDL{}
	// Read the file
	content, err := os.ReadFile(path)
	if err != nil {
		return fdl, errors.New("cannot read the file, please check the path")
	}
	// Change \r\n line ending to \n to avoid YAML unmarshal errors
	safeContent := strings.Replace(string(content), "\r\n", "\n", -1)
	content = []byte(safeContent)

	// Unmarshal the FDL
	err = yaml.Unmarshal(content, fdl)
	if err != nil {
		return fdl, errors.New("the FDL file is not valid, please check its definition")
	}

	for _, element := range fdl.Functions.Oscar {
		for clusterID, svc := range element {
			// Embed script
			if svc.Script != "" || svc.Synchronous.Mode != types.SynchronousHTTP {
				scriptPath := getScriptPath(svc.Script, path)
				script, err := os.ReadFile(scriptPath)
				if err != nil {
					return fdl, fmt.Errorf("cannot load the script \"%s\" of service \"%s\", please check the path", scriptPath, svc.Name)
				}
				svc.Script = string(script)
			}

			// Set ClusterID
			svc.ClusterID = clusterID

			// Embed StorageProviders
			svc.StorageProviders = fdl.StorageProviders

			// Embed Clusters
			svc.Clusters = fdl.Clusters
		}

	}

	return fdl, nil
}

// GetService gets a service from a cluster
func GetService(c *cluster.Cluster, name string) (svc *types.Service, err error) {
	getServiceURL, err := url.Parse(c.Endpoint)
	if err != nil {
		return svc, cluster.ErrParsingEndpoint
	}
	getServiceURL.Path = path.Join(getServiceURL.Path, servicesPath, name)

	req, err := http.NewRequest(http.MethodGet, getServiceURL.String(), nil)
	if err != nil {
		return svc, cluster.ErrMakingRequest
	}

	client, err := c.GetClientSafe()
	if err != nil {
		return svc, err
	}

	res, err := client.Do(req)
	if err != nil {
		return svc, cluster.ErrSendingRequest
	}
	defer res.Body.Close()

	if err := cluster.CheckStatusCode(res); err != nil {
		return svc, err
	}

	// Decode the response body into the info struct
	err = json.NewDecoder(res.Body).Decode(&svc)
	if err != nil {
		return svc, err
	}

	return svc, nil
}

// ListServices gets a service from a cluster
func ListServices(c *cluster.Cluster) (svcList []*types.Service, err error) {
	return ListServicesWithContext(context.Background(), c)
}

// ListServicesWithContext gets a service from a cluster honouring context cancellation.
func ListServicesWithContext(ctx context.Context, c *cluster.Cluster) (svcList []*types.Service, err error) {
	if ctx == nil {
		ctx = context.Background()
	}

	getServicesURL, err := url.Parse(c.Endpoint)
	if err != nil {
		return svcList, cluster.ErrParsingEndpoint
	}
	getServicesURL.Path = path.Join(getServicesURL.Path, servicesPath)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, getServicesURL.String(), nil)
	if err != nil {
		return svcList, cluster.ErrMakingRequest
	}

	client, err := c.GetClientSafe()
	if err != nil {
		return svcList, err
	}

	res, err := client.Do(req)
	if err != nil {
		return svcList, cluster.ErrSendingRequest
	}
	defer res.Body.Close()

	if err := cluster.CheckStatusCode(res); err != nil {
		return svcList, err
	}

	// Decode the response body into the info struct
	err = json.NewDecoder(res.Body).Decode(&svcList)
	if err != nil {
		return svcList, err
	}

	return svcList, nil
}

// RemoveService removes a service from a cluster
func RemoveService(c *cluster.Cluster, name string) error {
	removeServiceURL, err := url.Parse(c.Endpoint)
	if err != nil {
		return cluster.ErrParsingEndpoint
	}
	removeServiceURL.Path = path.Join(removeServiceURL.Path, servicesPath, name)

	req, err := http.NewRequest(http.MethodDelete, removeServiceURL.String(), nil)
	if err != nil {
		return cluster.ErrMakingRequest
	}

	client, err := c.GetClientSafe()
	if err != nil {
		return err
	}

	res, err := client.Do(req)
	if err != nil {
		return cluster.ErrSendingRequest
	}
	defer res.Body.Close()

	if err := cluster.CheckStatusCode(res); err != nil {
		return err
	}

	return nil
}

// ApplyService creates or edit a service in the specified cluster
func ApplyService(svc *types.Service, c *cluster.Cluster, method string) error {
	// Check valid methods (only POST and PUT are allowed)
	if method != http.MethodPost && method != http.MethodPut {
		return errors.New("invalid method")
	}

	applyServiceURL, err := url.Parse(c.Endpoint)
	if err != nil {
		return cluster.ErrParsingEndpoint
	}
	applyServiceURL.Path = path.Join(applyServiceURL.Path, servicesPath)
	// Marshal service
	svcBytes, err := json.Marshal(svc)
	if err != nil {
		return fmt.Errorf("cannot encode the service \"%s\", please check its definition", svc.Name)
	}
	reqBody := bytes.NewBuffer(svcBytes)

	// Make the request
	req, err := http.NewRequest(method, applyServiceURL.String(), reqBody)
	if err != nil {
		return cluster.ErrMakingRequest
	}

	client, err := c.GetClientSafe()
	if err != nil {
		return err
	}
	// Increase timeout to avoid errors due to daemonset execution
	if svc.ImagePrefetch {
		client, err = c.GetClientSafe(400)
		if err != nil {
			return err
		}
	}
	res, err := client.Do(req)
	if err != nil {
		return cluster.ErrSendingRequest
	}
	defer res.Body.Close()

	if err := cluster.CheckStatusCode(res); err != nil {
		return err
	}

	return nil
}

// RunService invokes a service synchronously (a Serverless backend in the cluster is required)
func RunService(c *cluster.Cluster, name string, token string, endpoint string, input io.Reader, header string) (responseBody io.ReadCloser, err error) {
	client := &http.Client{Timeout: time.Second * runServiceTimeoutSeconds}
	if token == "" {
		client, err = c.GetClientSafe(runServiceTimeoutSeconds)
		if err != nil {
			return nil, err
		}
		if reflect.TypeOf(client.Transport).String() == cluster.BASIC_AUTH {
			svc, err := GetService(c, name)
			if err != nil {
				return nil, err
			}
			c.SetToken(client, svc.Token)
		}
	} else {
		client = http.DefaultClient
	}
	var runServiceURL *url.URL
	if endpoint != "" {
		runServiceURL, err = url.Parse(endpoint)
	} else {
		runServiceURL, err = url.Parse(c.Endpoint)
	}

	if err != nil {
		return nil, cluster.ErrParsingEndpoint
	}
	runServiceURL.Path = path.Join(runServiceURL.Path, runPath, name)
	// Make the request
	req, err := http.NewRequest(http.MethodPost, runServiceURL.String(), input)
	if err != nil {
		return nil, cluster.ErrMakingRequest
	}
	// Raw file uploads can use a fixed length without buffering the body.
	if file, ok := input.(*os.File); ok {
		info, err := file.Stat()
		if err != nil {
			return nil, fmt.Errorf("checking input file size: %w", err)
		}
		if info.Mode().IsRegular() {
			offset, err := file.Seek(0, io.SeekCurrent)
			if err != nil {
				return nil, fmt.Errorf("checking input file position: %w", err)
			}
			req.ContentLength = max(0, info.Size()-offset)
			if req.ContentLength == 0 {
				defer file.Close()
				req.Body = http.NoBody
			}
		}
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if header != "" {
		for _, lines := range strings.Split(header, ",") {
			chunck := strings.Split(lines, ":")
			req.Header.Add(chunck[0], chunck[1])
		}

	}
	res, err := client.Do(req)

	if err != nil {
		return nil, cluster.ErrSendingRequest
	}

	if err := cluster.CheckStatusCode(res); err != nil {
		return nil, err
	}

	return res.Body, nil
}

// JobService invokes a service asynchronously
func JobService(c *cluster.Cluster, name string, token string, endpoint string, input io.Reader) (responseBody io.ReadCloser, err error) {
	client := http.DefaultClient
	if token == "" {
		client, err = c.GetClientSafe()
		if err != nil {
			return nil, err
		}
		if reflect.TypeOf(client.Transport).String() == "*cluster.basicAuthRoundTripper" {
			svc, err := GetService(c, name)
			if err != nil {
				return nil, err
			}
			c.SetToken(client, svc.Token)
		}
	} else {
		client = http.DefaultClient
	}

	var jobServiceURL *url.URL
	if endpoint != "" {
		jobServiceURL, err = url.Parse(endpoint)
	} else {
		jobServiceURL, err = url.Parse(c.Endpoint)
	}

	if err != nil {
		return nil, cluster.ErrParsingEndpoint
	}
	jobServiceURL.Path = path.Join(jobServiceURL.Path, jobPath, name)
	// Make the request
	req, err := http.NewRequest(http.MethodPost, jobServiceURL.String(), input)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if err != nil {
		return nil, cluster.ErrMakingRequest
	}
	res, err := client.Do(req)

	if err != nil {
		return nil, cluster.ErrSendingRequest
	}

	if err := cluster.CheckStatusCode(res); err != nil {
		return nil, err
	}

	return res.Body, nil
}

func getScriptPath(scriptPath string, servicePath string) string {
	return filepath.Dir(servicePath) + "/" + scriptPath
}
