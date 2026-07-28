// Copyright 2021 GoEdge CDN goedge.cdn@gmail.com. All rights reserved.

package dns

import (
	"encoding/json"

	"github.com/TeaOSLab/EdgeAdmin/internal/web/actions/actionutils"
	"github.com/TeaOSLab/EdgeAdmin/internal/web/actions/default/clusters/cluster/node/nodeutils"
	"github.com/TeaOSLab/EdgeCommon/pkg/langs/codes"
	"github.com/TeaOSLab/EdgeCommon/pkg/rpc/pb"
	"github.com/iwind/TeaGo/actions"
	"github.com/iwind/TeaGo/lists"
	"github.com/iwind/TeaGo/maps"
)

type IndexAction struct {
	actionutils.ParentAction
}

func (this *IndexAction) Init() {
	this.Nav("", "node", "update")
	this.SecondMenu("dns")
}

func (this *IndexAction) RunGet(params struct {
	NodeId int64
}) {
	node, err := nodeutils.InitNodeInfo(this.Parent(), params.NodeId)
	if err != nil {
		this.ErrorPage(err)
		return
	}

	// DNS相关
	var clusters = []*pb.NodeCluster{node.NodeCluster}
	clusters = append(clusters, node.SecondaryNodeClusters...)
	var clusterDNSRouteMaps = []maps.Map{}
	for _, cluster := range clusters {
		dnsInfoResp, err := this.RPC().NodeRPC().FindEnabledNodeDNS(this.AdminContext(), &pb.FindEnabledNodeDNSRequest{
			NodeId:        params.NodeId,
			NodeClusterId: cluster.Id,
		})
		if err != nil {
			this.ErrorPage(err)
			return
		}
		var dnsInfo = dnsInfoResp.Node
		if dnsInfo == nil {
			continue
		}

		var routeMaps = []maps.Map{}
		for _, route := range dnsInfo.Routes {
			routeMaps = append(routeMaps, maps.Map{
				"domainId":   dnsInfo.DnsDomainId,
				"domainName": dnsInfo.DnsDomainName,
				"code":       route.Code,
				"name":       route.Name,
			})
		}

		var allRouteMaps = []maps.Map{}
		if dnsInfo.DnsDomainId > 0 {
			routesResp, err := this.RPC().DNSDomainRPC().FindAllDNSDomainRoutes(this.AdminContext(), &pb.FindAllDNSDomainRoutesRequest{DnsDomainId: dnsInfo.DnsDomainId})
			if err != nil {
				this.ErrorPage(err)
				return
			}
			for _, route := range routesResp.Routes {
				allRouteMaps = append(allRouteMaps, maps.Map{
					"domainId":   dnsInfo.DnsDomainId,
					"domainName": dnsInfo.DnsDomainName,
					"name":       route.Name,
					"code":       route.Code,
				})
			}
		}

		clusterDNSRouteMaps = append(clusterDNSRouteMaps, maps.Map{
			"clusterId":   cluster.Id,
			"clusterName": cluster.Name,
			"domainId":    dnsInfo.DnsDomainId,
			"domainName":  dnsInfo.DnsDomainName,
			"routes":      routeMaps,
			"allRoutes":   allRouteMaps,
		})
	}

	this.Data["clusterDNSRoutes"] = clusterDNSRouteMaps

	this.Show()
}

func (this *IndexAction) RunPost(params struct {
	NodeId        int64
	NodeClusterId int64
	DnsDomainId   int64
	DnsRoutesJSON []byte

	Must *actions.Must
	CSRF *actionutils.CSRF
}) {
	defer this.CreateLogInfo(codes.NodeDNS_LogUpdateNodeDNS, params.NodeId)

	var rawRouteCodes = []string{}
	if len(params.DnsRoutesJSON) > 0 {
		err := json.Unmarshal(params.DnsRoutesJSON, &rawRouteCodes)
		if err != nil {
			this.ErrorPage(err)
			return
		}
	}

	// remove duplications
	var dnsRouteCodes = []string{}
	for _, routeCode := range rawRouteCodes {
		if !lists.ContainsString(dnsRouteCodes, routeCode) {
			dnsRouteCodes = append(dnsRouteCodes, routeCode)
		}
	}

	_, err := this.RPC().NodeRPC().UpdateNodeDNS(this.AdminContext(), &pb.UpdateNodeDNSRequest{
		NodeId:        params.NodeId,
		NodeClusterId: params.NodeClusterId,
		IpAddr:        "",
		DnsDomainId:   params.DnsDomainId,
		Routes:        dnsRouteCodes,
	})
	if err != nil {
		this.ErrorPage(err)
		return
	}

	this.Success()
}
