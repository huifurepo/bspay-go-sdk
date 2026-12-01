/**
 * 支付宝分期前置营销接口
 *
 * @Author sdk-generator
 * @Description 汇付天下
 */
package BsPaySdk

import "encoding/json"

type V3MarketingPreQueryRequest struct {
    HuifuId string `json:"huifu_id" structs:"huifu_id"` // 汇付商户号
    ReqDate string `json:"req_date" structs:"req_date"` // 请求日期
    ReqSeqId string `json:"req_seq_id" structs:"req_seq_id"` // 请求流水号
    TransAmt string `json:"trans_amt" structs:"trans_amt"` // 订单金额
    SubMerId string `json:"sub_mer_id" structs:"sub_mer_id"` // 二级商户号
    BuyerId string `json:"buyer_id" structs:"buyer_id"` // 支付宝用户ID

	ExtendInfos map[string]interface{} `json:"extend_infos" structs:"extend_infos"` // 扩展字段
}

func (bp *BsPay) StrV3MarketingPreQueryRequest(reqStr string) (map[string]interface{}, error) {
	reqParam := V3MarketingPreQueryRequest{}
	json.Unmarshal([]byte(reqStr), &reqParam)
    json.Unmarshal([]byte(reqStr), &reqParam.ExtendInfos)
	return bp.V3MarketingPreQueryRequest(reqParam)
}

func (bp *BsPay) V3MarketingPreQueryRequest(reqParam V3MarketingPreQueryRequest) (map[string]interface{}, error) {
	var url = BASE_API_TEST_URL_V2
	if bp.IsProdMode {
		url = BASE_API_URL_V2
	}
	reqUrl := url + V3_MARKETING_PRE_QUERY
    return PostRequest(reqUrl, ToMap(reqParam), bp.Msc)
}
