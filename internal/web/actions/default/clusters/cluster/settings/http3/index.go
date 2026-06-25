package http3

import (
	"encoding/json"

	"github.com/TeaOSLab/EdgeAdmin/internal/web/actions/actionutils"
	"github.com/TeaOSLab/EdgeCommon/pkg/langs/codes"
	"github.com/TeaOSLab/EdgeCommon/pkg/nodeconfigs"
	"github.com/TeaOSLab/EdgeCommon/pkg/rpc/pb"
	"github.com/iwind/TeaGo/actions"
)

type IndexAction struct {
	actionutils.ParentAction
}

func (this *IndexAction) Init() {
	this.Nav("", "setting", "")
	this.SecondMenu("http3")
}

func (this *IndexAction) RunGet(params struct {
	ClusterId int64
}) {
	resp, err := this.RPC().NodeClusterRPC().FindNodeClusterHTTP3Policy(this.AdminContext(), &pb.FindNodeClusterHTTP3PolicyRequest{
		NodeClusterId: params.ClusterId,
	})
	if err != nil {
		this.ErrorPage(err)
		return
	}

	policy, err := parseHTTP3PolicyJSON(resp.Http3PolicyJSON)
	if err != nil {
		this.ErrorPage(err)
		return
	}
	this.Data["http3Policy"] = policy

	this.Show()
}

func (this *IndexAction) RunPost(params struct {
	ClusterId             int64
	IsOn                  bool
	Port                  int
	SupportMobileBrowsers bool

	Must *actions.Must
	CSRF *actionutils.CSRF
}) {
	defer this.CreateLogInfo(codes.ServerHTTP3_LogUpdateClusterHTTP3Policy, params.ClusterId)

	policy := &nodeconfigs.HTTP3Policy{
		IsOn:                  params.IsOn,
		Port:                  params.Port,
		SupportMobileBrowsers: params.SupportMobileBrowsers,
	}
	err := policy.Init()
	if err != nil {
		this.Fail("配置校验失败：" + err.Error())
	}

	policyJSON, err := json.Marshal(policy)
	if err != nil {
		this.ErrorPage(err)
		return
	}

	_, err = this.RPC().NodeClusterRPC().UpdateNodeClusterHTTP3Policy(this.AdminContext(), &pb.UpdateNodeClusterHTTP3PolicyRequest{
		NodeClusterId:   params.ClusterId,
		Http3PolicyJSON: policyJSON,
	})
	if err != nil {
		this.ErrorPage(err)
		return
	}

	this.Success()
}

func parseHTTP3PolicyJSON(policyJSON []byte) (*nodeconfigs.HTTP3Policy, error) {
	policy := nodeconfigs.NewHTTP3Policy()
	if len(policyJSON) > 0 {
		err := json.Unmarshal(policyJSON, policy)
		if err != nil {
			return nil, err
		}
	}
	err := policy.Init()
	if err != nil {
		return nil, err
	}
	return policy, nil
}
