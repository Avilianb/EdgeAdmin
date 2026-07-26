package domains

import (
	"github.com/TeaOSLab/EdgeAdmin/internal/web/actions/actionutils"
	"github.com/TeaOSLab/EdgeCommon/pkg/iputils"
	"github.com/TeaOSLab/EdgeCommon/pkg/rpc/pb"
	"github.com/iwind/TeaGo/maps"
)

type NodesPopupAction struct {
	actionutils.ParentAction
}

func (this *NodesPopupAction) Init() {
	this.Nav("", "", "")
}

func (this *NodesPopupAction) RunGet(params struct {
	DomainId int64
}) {
	this.Data["domainId"] = params.DomainId

	// 域名信息
	domainResp, err := this.RPC().DNSDomainRPC().FindBasicDNSDomain(this.AdminContext(), &pb.FindBasicDNSDomainRequest{
		DnsDomainId: params.DomainId,
	})
	if err != nil {
		this.ErrorPage(err)
		return
	}
	var domain = domainResp.DnsDomain
	if domain == nil {
		this.NotFound("dnsDomain", params.DomainId)
		return
	}

	this.Data["domain"] = domain.Name

	// 集群
	var clusterMaps = []maps.Map{}
	clustersResp, err := this.RPC().NodeClusterRPC().FindAllEnabledNodeClustersWithDNSDomainId(this.AdminContext(), &pb.FindAllEnabledNodeClustersWithDNSDomainIdRequest{DnsDomainId: params.DomainId})
	if err != nil {
		this.ErrorPage(err)
		return
	}

	for _, cluster := range clustersResp.NodeClusters {
		// 默认值
		var defaultRoute = cluster.DnsDefaultRoute

		// 节点DNS解析记录
		nodesResp, err := this.RPC().NodeRPC().FindAllEnabledNodesDNSWithNodeClusterId(this.AdminContext(), &pb.FindAllEnabledNodesDNSWithNodeClusterIdRequest{
			NodeClusterId: cluster.Id,
			IsInstalled:   true,
		})
		if err != nil {
			this.ErrorPage(err)
			return
		}
		var nodeMaps = []maps.Map{}
		for _, node := range nodesResp.Nodes {
			var routeMaps = []maps.Map{}
			var countResolvedRoutes = 0

			if len(node.Routes) > 0 {
				for _, route := range node.Routes {
					// 检查是否有域名解析记录
					var isResolved = false
					if len(route.Name) > 0 && len(node.IpAddr) > 0 && len(cluster.DnsName) > 0 {
						var recordType = "A"
						if iputils.IsIPv6(node.IpAddr) {
							recordType = "AAAA"
						}
						checkResp, err := this.RPC().DNSDomainRPC().ExistDNSDomainRecord(this.AdminContext(), &pb.ExistDNSDomainRecordRequest{
							DnsDomainId: params.DomainId,
							Name:        cluster.DnsName,
							Type:        recordType,
							Route:       route.Code,
							Value:       node.IpAddr,
						})
						if err != nil {
							this.ErrorPage(err)
							return
						}
						isResolved = checkResp.IsOk
					}

					if isResolved {
						countResolvedRoutes++
					}
					routeMaps = append(routeMaps, maps.Map{
						"name":       route.Name,
						"code":       route.Code,
						"isResolved": isResolved,
					})
				}
			} else {
				// 默认线路
				var isResolved = false
				var routeName = ""
				if len(defaultRoute) > 0 {
					var recordType = "A"
					if iputils.IsIPv6(node.IpAddr) {
						recordType = "AAAA"
					}
					checkResp, err := this.RPC().DNSDomainRPC().ExistDNSDomainRecord(this.AdminContext(), &pb.ExistDNSDomainRecordRequest{
						DnsDomainId: cluster.DnsDomainId,
						Name:        cluster.DnsName,
						Type:        recordType,
						Route:       defaultRoute,
						Value:       node.IpAddr,
					})
					if err != nil {
						this.ErrorPage(err)
						return
					}
					isResolved = checkResp.IsOk
					routeName = "默认线路"
				}
				if isResolved {
					countResolvedRoutes++
				}
				routeMaps = append(routeMaps, maps.Map{
					"name":       routeName,
					"code":       defaultRoute,
					"isResolved": isResolved,
				})
			}

			nodeMaps = append(nodeMaps, maps.Map{
				"id":                  node.Id,
				"name":                node.Name,
				"ipAddr":              node.IpAddr,
				"routes":              routeMaps,
				"countRoutes":         len(routeMaps),
				"countResolvedRoutes": countResolvedRoutes,
				"clusterId":           node.NodeClusterId,
				"isOk":                len(routeMaps) > 0 && countResolvedRoutes == len(routeMaps),
			})
		}

		if len(nodeMaps) == 0 {
			continue
		}

		clusterMaps = append(clusterMaps, maps.Map{
			"id":      cluster.Id,
			"name":    cluster.Name,
			"dnsName": cluster.DnsName,
			"nodes":   nodeMaps,
		})
	}
	this.Data["clusters"] = clusterMaps

	this.Show()
}
