/**
 * 分期支付 - 示例
 *
 * @Author sdk-generator
 * @Description 汇付天下
 */
package V2TradeInstallmentPaymentRequestDemo

import (
    "encoding/json"
	"fmt"
	"github.com/huifurepo/bspay-go-sdk/BsPaySdk"
	"github.com/huifurepo/bspay-go-sdk/ut/tool"
)

func V2TradeInstallmentPaymentRequestDemo() {
    // 1. 数据初始化
	dgSDK, _ := BsPaySdk.NewBsPay(true, "./config/config.json")

    // 2.组装请求参数
    dgReq := BsPaySdk.V2TradeInstallmentPaymentRequest{
        // 请求日期
        ReqDate:tool.GetCurrentDate(),
        // 请求流水号
        ReqSeqId:tool.GetReqSeqId(),
        // 商户号
        HuifuId:"6666000100000000",
        // 交易金额
        TransAmt:"100.00",
        // 分期数
        InstallmentNum:"3",
        // 商品描述
        GoodsDesc:"手机",
        // 安全信息
        RiskCheckData:get3b0fef6d06604d26AbffA7e31aa7c084(),
        // 京东白条分期信息trans_type&#x3D;JDBT时，必填jsonObject字符串，京东白条分期相关信息通过该参数集上送
        JdbtData:get3ebb29245fa14cc8B62332c01fb31484(),
        // 银联聚分期信息trans_type&#x3D;YLJFQ-银联聚分期时，必填jsonObject字符串，银联聚分期相关信息通过该参数集上送
        // YljfqData:get71a9c8baBd18471cAfec986c4c37ca78(),
    }
    // 设置非必填字段
	dgReq.ExtendInfos = getExtendInfos()

    fmt.Println("请求时间:", tool.GetCurrentTime())
	respStr, _ := json.Marshal(dgReq)
    fmt.Println("请求数据:", string(respStr))

    // 3. 发起API调用
    resp, err := dgSDK.V2TradeInstallmentPaymentRequest(dgReq)
  	if err != nil {
		fmt.Println("请求异常:", err)
	}

	fmt.Println("返回数据:", resp)
}

/**
 * 非必填字段
 */
func getExtendInfos() map[string]interface{} {
    // 设置非必填字段
    extendInfoMap := make(map[string]interface{})
    // 账户号
    // extendInfoMap["acct_id"] = ""
    // 交易类型
    // extendInfoMap["trans_type"] = ""
    // 支付场景
    // extendInfoMap["pay_scene"] = ""
    // 交易有效期
    extendInfoMap["time_expire"] = "20241008235959"
    // 手续费扣款标志
    // extendInfoMap["fee_flag"] = ""
    // 延时标识
    // extendInfoMap["delay_acct_flag"] = ""
    // 备注
    extendInfoMap["remark"] = "备注"
    // 异步通知地址
    extendInfoMap["notify_url"] = "https://www.baidu.com/onlineAsync"
    // 商户贴息标记
    // extendInfoMap["fq_mer_discount_flag"] = ""
    // 分账对象
    extendInfoMap["acct_split_bunch"] = getBbb49b81Ed224d60B5a90888176feeed()
    return extendInfoMap
}

func getD52b713240fa4341Bb4bAefac1ec6f60() interface{} {
    dto := make(map[string]interface{})
    // 商户号
    dto["huifu_id"] = "6666000100000000"
    // 分账金额
    dto["div_amt"] = ""
    // 分账百分比
    dto["percentage_div"] = "70.00"
    // 账户号
    dto["acct_id"] = ""

    dtoList := [1]interface{}{dto}
    return dtoList
}

func getBbb49b81Ed224d60B5a90888176feeed() string {
    dto := make(map[string]interface{})
    // 百分比分账标志
    dto["percentage_flag"] = "Y"
    // 是否净值分账
    dto["is_clean_split"] = "N"
    // 分账明细
    dto["acct_infos"] = getD52b713240fa4341Bb4bAefac1ec6f60()

    dtoByte, _ := json.Marshal(dto)
    return string(dtoByte)
}

func get3b0fef6d06604d26AbffA7e31aa7c084() string {
    dto := make(map[string]interface{})
    // 经度
    dto["longitude"] = "126.630128"
    // 纬度
    dto["latitude"] = "126.630128"
    // 基站地址
    dto["base_station"] = "3"
    // IP地址
    dto["ip_addr"] = "182.33.21.4"

    dtoByte, _ := json.Marshal(dto)
    return string(dtoByte)
}

func get6e9ec526C42b4a02B5d32e43989f7c83() interface{} {
    dto := make(map[string]interface{})
    // 收货人姓名
    // dto["name"] = "test"
    // 收货省
    // dto["province"] = "test"
    // 收货市
    // dto["city"] = "test"
    // 收货区
    // dto["county"] = "test"
    // 收货地址
    // dto["address"] = "test"
    // 收货手机号
    // dto["mobile"] = "test"

    return dto;
}

func get5e9f5d56Efab4b79861f4984a8950387() interface{} {
    dto := make(map[string]interface{})
    // 消费场景
    // dto["scene"] = "test"
    // 配送方式
    // dto["pickup"] = "test"
    // 下单设备号
    // dto["order_eid"] = "test"
    // 下单账号
    // dto["order_account"] = "test"
    // 下单账号注册时间
    // dto["acct_reg_time"] = "test"
    // SN码
    // dto["sn_code"] = "test"

    return dto;
}

func get3ebb29245fa14cc8B62332c01fb31484() string {
    dto := make(map[string]interface{})
    // 商品数量
    dto["goods_num"] = "3"
    // 商品名称
    // dto["goods_name"] = "test"
    // 商品类型
    // dto["goods_type"] = "test"
    // 商品单价
    // dto["goods_price"] = "test"
    // 下单来源
    dto["order_source"] = "微信APP扫一扫"
    // 请求来源类型
    dto["order_source_type"] = "H5"
    // 收货信息规则：风控信息.配送场景risk_info.pickup&#x3D;01时，必填jsonObject对象
    // dto["receiver_info"] = get6e9ec526C42b4a02B5d32e43989f7c83()
    // 风控信息
    // dto["risk_info"] = get5e9f5d56Efab4b79861f4984a8950387()
    // 同步通知页面
    dto["callback_url"] = "https://www.baidu.com"

    dtoByte, _ := json.Marshal(dto)
    return string(dtoByte)
}

func getD43a0a91408f4a358a22Feea8a62c67e() interface{} {
    dto := make(map[string]interface{})
    // 证件类型
    // dto["certify_type"] = "test"
    // 证件号码原文最大为20位，密文最大长度为2048；使用斗拱公钥做RSA加密；示例值：b9LE5RccVVLChrHgo9lvp……PhWhjKrWg2NPfbe0mkQ&#x3D;&#x3D;
    // dto["certify_no"] = "test"
    // 姓名
    // dto["customer_name"] = "test"

    return dto;
}

func getEa0751c8F0904334910f35597cf55527() interface{} {
    dto := make(map[string]interface{})
    // 标记类型
    // dto["token_type"] = "test"
    // 标记请求id
    // dto["token_id"] = "test"
    // 支付标记
    // dto["token"] = "test"

    return dto;
}

func get71a9c8baBd18471cAfec986c4c37ca78() string {
    dto := make(map[string]interface{})
    // 限定付款银行卡号原文最大为20位，密文最大长度为2048；使用斗拱公钥做RSA加密；限定付款银行卡号与限定付款银行卡号掩码仅需上送一个,若限定了卡号信息该笔订单无法在pay_info拉起支付页面更换卡号支付示例值：b9LE5RccVVLChrHgo9lvp……PhWhjKrWg2NPfbe0mkQ&#x3D;&#x3D;
    // dto["limit_pay_card_no"] = "test"
    // 限定付款银行卡号掩码商户限定付款银行卡号掩码支付，需同时上送用户手机号码，仅在scene_flag&#x3D;02联合登陆场景下使用。卡号与卡号掩码仅需上送一个(掩码卡号必须是前六后四中间6个\*)
    // dto["limit_pay_card_no_mask"] = "test"
    // 手机号原文最大为11位，密文最大长度为2048；使用斗拱公钥做RSA加密；联合登陆场景下上送用户手机号(白名单商户才能支持联登)示例值：b9LE5RccVVLChrHgo9lvp……PhWhjKrWg2NPfbe0mkQ&#x3D;&#x3D;
    // dto["phone_no"] = "test"
    // 限定付款卡号银行代码简称商户想指定银行分期支付，则填上该值，取值银行代码简称，多个银行代码用&amp;分开。若上送了卡号或卡号掩码无需上送改字段，若上送需与卡号对应银行保持一致。银行代码简称：ICBC
    // dto["limit_bank_name"] = "test"
    // 场景标识01-保险实名认证：仅对保险商户使用，聚分期在持卡人分期付款前获取用户授权同意后向通过“保险实名验证接口”向商户加密传输实名信息，由保险商户验证是否与保单实名信息一致，若一致继续付款。（保险实名验证场景下无法进行联合登陆）02-联合登陆：商户侧对持卡人完成了登陆验证且为银联可信商户，聚分期对持卡人不进行登陆验证。在该场景下需同时上送登陆状态。03-限定身份信息：商户上送持卡人实名信息（customer_info）（需同时上送姓名、证件类型、证件号），银联会校验持卡人付款卡号的实名信息与商户上送的是否一致，若不一致则无法支付。若在联合登陆场景下使用限定身份信息功能，则场景标志为03-限定身份信息，同时上送登陆状态及手机号。
    // dto["scene_flag"] = "test"
    // 登录状态N-未登录，Y-已登录，登录状态：联合登陆场景下上送登陆状态，表明用户在商户侧的登陆状态，不上送默认为N。
    // dto["login_state"] = "test"
    // 门店标识用来标识商户的门店信息
    // dto["store_info"] = "test"
    // 门店名称用于前端展示商户门店名称。（需与store_info一起上送该字段，不能单独上送），不能超过15个汉字和字符
    // dto["store_name"] = "test"
    // 身份信息身份信息：场景标识为“01-实名认证”情况下，必须上送实名信息；场景标识为“02-联合登陆”下，可选上送。注：（1）实名认证场景下需同时上送姓名及证件号码（2）联合登录场景下可选上送姓名及证件号码（3）限定身份信息场景下必须上送姓名，证件号码可选上送，支持上送全量证件。
    // dto["customer_info"] = getD43a0a91408f4a358a22Feea8a62c67e()
    // 商品详细信息
    // dto["body_info"] = ""
    // 同步通知页面
    // dto["callback_url"] = ""
    // 标记化支付信息
    // dto["token_pay_info"] = getEa0751c8F0904334910f35597cf55527()

    dtoByte, _ := json.Marshal(dto)
    return string(dtoByte)
}

