// Copyright 2023 GoEdge CDN goedge.cdn@gmail.com. All rights reserved. Official site: https://goedge.cloud .
//go:build !plus

package https

import (
	"encoding/json"

	"github.com/TeaOSLab/EdgeCommon/pkg/nodeconfigs"
	"github.com/TeaOSLab/EdgeCommon/pkg/rpc/pb"
)

func (this *IndexAction) checkSupportsHTTP3(clusterId int64) (bool, error) {
	resp, err := this.RPC().NodeClusterRPC().FindNodeClusterHTTP3Policy(this.AdminContext(), &pb.FindNodeClusterHTTP3PolicyRequest{
		NodeClusterId: clusterId,
	})
	if err != nil {
		return false, err
	}

	policy := nodeconfigs.NewHTTP3Policy()
	if len(resp.Http3PolicyJSON) > 0 {
		err = json.Unmarshal(resp.Http3PolicyJSON, policy)
		if err != nil {
			return false, err
		}
	}
	err = policy.Init()
	if err != nil {
		return false, err
	}
	return policy.IsOn, nil
}
