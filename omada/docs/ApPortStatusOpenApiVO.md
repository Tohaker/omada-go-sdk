# ApPortStatusOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Duplex** | Pointer to **int32** | Real-time duplex mode. 1: half; 2: full. | [optional] 
**LinkSpeed** | Pointer to **int32** | Real-time link speed. 1: 10 Mbps; 2: 100 Mbps; 3: 1000 Mbps; 4: 10 Gbps. | [optional] 
**LinkStatus** | Pointer to **int32** | Link status. 1: link up; 0: link down. | [optional] 
**LogicUplinkPort** | Pointer to **bool** | Whether the port is a logical uplink port reported by the device. | [optional] 
**RxBytes** | Pointer to **int64** | Received bytes on the downlink port. | [optional] 
**SupportInform** | Pointer to **bool** | Whether the device supports reporting port link status through Inform. | [optional] 
**TxBytes** | Pointer to **int64** | Transmitted bytes on the downlink port. | [optional] 
**UplinkPort** | Pointer to **bool** | Whether the port is an actual topology uplink port. | [optional] 
**VoipState** | Pointer to **int32** | Voice port state. 0: off-hook; 1: on-hook. | [optional] 

## Methods

### NewApPortStatusOpenApiVO

`func NewApPortStatusOpenApiVO() *ApPortStatusOpenApiVO`

NewApPortStatusOpenApiVO instantiates a new ApPortStatusOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApPortStatusOpenApiVOWithDefaults

`func NewApPortStatusOpenApiVOWithDefaults() *ApPortStatusOpenApiVO`

NewApPortStatusOpenApiVOWithDefaults instantiates a new ApPortStatusOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDuplex

`func (o *ApPortStatusOpenApiVO) GetDuplex() int32`

GetDuplex returns the Duplex field if non-nil, zero value otherwise.

### GetDuplexOk

`func (o *ApPortStatusOpenApiVO) GetDuplexOk() (*int32, bool)`

GetDuplexOk returns a tuple with the Duplex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuplex

`func (o *ApPortStatusOpenApiVO) SetDuplex(v int32)`

SetDuplex sets Duplex field to given value.

### HasDuplex

`func (o *ApPortStatusOpenApiVO) HasDuplex() bool`

HasDuplex returns a boolean if a field has been set.

### GetLinkSpeed

`func (o *ApPortStatusOpenApiVO) GetLinkSpeed() int32`

GetLinkSpeed returns the LinkSpeed field if non-nil, zero value otherwise.

### GetLinkSpeedOk

`func (o *ApPortStatusOpenApiVO) GetLinkSpeedOk() (*int32, bool)`

GetLinkSpeedOk returns a tuple with the LinkSpeed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinkSpeed

`func (o *ApPortStatusOpenApiVO) SetLinkSpeed(v int32)`

SetLinkSpeed sets LinkSpeed field to given value.

### HasLinkSpeed

`func (o *ApPortStatusOpenApiVO) HasLinkSpeed() bool`

HasLinkSpeed returns a boolean if a field has been set.

### GetLinkStatus

`func (o *ApPortStatusOpenApiVO) GetLinkStatus() int32`

GetLinkStatus returns the LinkStatus field if non-nil, zero value otherwise.

### GetLinkStatusOk

`func (o *ApPortStatusOpenApiVO) GetLinkStatusOk() (*int32, bool)`

GetLinkStatusOk returns a tuple with the LinkStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinkStatus

`func (o *ApPortStatusOpenApiVO) SetLinkStatus(v int32)`

SetLinkStatus sets LinkStatus field to given value.

### HasLinkStatus

`func (o *ApPortStatusOpenApiVO) HasLinkStatus() bool`

HasLinkStatus returns a boolean if a field has been set.

### GetLogicUplinkPort

`func (o *ApPortStatusOpenApiVO) GetLogicUplinkPort() bool`

GetLogicUplinkPort returns the LogicUplinkPort field if non-nil, zero value otherwise.

### GetLogicUplinkPortOk

`func (o *ApPortStatusOpenApiVO) GetLogicUplinkPortOk() (*bool, bool)`

GetLogicUplinkPortOk returns a tuple with the LogicUplinkPort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLogicUplinkPort

`func (o *ApPortStatusOpenApiVO) SetLogicUplinkPort(v bool)`

SetLogicUplinkPort sets LogicUplinkPort field to given value.

### HasLogicUplinkPort

`func (o *ApPortStatusOpenApiVO) HasLogicUplinkPort() bool`

HasLogicUplinkPort returns a boolean if a field has been set.

### GetRxBytes

`func (o *ApPortStatusOpenApiVO) GetRxBytes() int64`

GetRxBytes returns the RxBytes field if non-nil, zero value otherwise.

### GetRxBytesOk

`func (o *ApPortStatusOpenApiVO) GetRxBytesOk() (*int64, bool)`

GetRxBytesOk returns a tuple with the RxBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRxBytes

`func (o *ApPortStatusOpenApiVO) SetRxBytes(v int64)`

SetRxBytes sets RxBytes field to given value.

### HasRxBytes

`func (o *ApPortStatusOpenApiVO) HasRxBytes() bool`

HasRxBytes returns a boolean if a field has been set.

### GetSupportInform

`func (o *ApPortStatusOpenApiVO) GetSupportInform() bool`

GetSupportInform returns the SupportInform field if non-nil, zero value otherwise.

### GetSupportInformOk

`func (o *ApPortStatusOpenApiVO) GetSupportInformOk() (*bool, bool)`

GetSupportInformOk returns a tuple with the SupportInform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportInform

`func (o *ApPortStatusOpenApiVO) SetSupportInform(v bool)`

SetSupportInform sets SupportInform field to given value.

### HasSupportInform

`func (o *ApPortStatusOpenApiVO) HasSupportInform() bool`

HasSupportInform returns a boolean if a field has been set.

### GetTxBytes

`func (o *ApPortStatusOpenApiVO) GetTxBytes() int64`

GetTxBytes returns the TxBytes field if non-nil, zero value otherwise.

### GetTxBytesOk

`func (o *ApPortStatusOpenApiVO) GetTxBytesOk() (*int64, bool)`

GetTxBytesOk returns a tuple with the TxBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTxBytes

`func (o *ApPortStatusOpenApiVO) SetTxBytes(v int64)`

SetTxBytes sets TxBytes field to given value.

### HasTxBytes

`func (o *ApPortStatusOpenApiVO) HasTxBytes() bool`

HasTxBytes returns a boolean if a field has been set.

### GetUplinkPort

`func (o *ApPortStatusOpenApiVO) GetUplinkPort() bool`

GetUplinkPort returns the UplinkPort field if non-nil, zero value otherwise.

### GetUplinkPortOk

`func (o *ApPortStatusOpenApiVO) GetUplinkPortOk() (*bool, bool)`

GetUplinkPortOk returns a tuple with the UplinkPort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUplinkPort

`func (o *ApPortStatusOpenApiVO) SetUplinkPort(v bool)`

SetUplinkPort sets UplinkPort field to given value.

### HasUplinkPort

`func (o *ApPortStatusOpenApiVO) HasUplinkPort() bool`

HasUplinkPort returns a boolean if a field has been set.

### GetVoipState

`func (o *ApPortStatusOpenApiVO) GetVoipState() int32`

GetVoipState returns the VoipState field if non-nil, zero value otherwise.

### GetVoipStateOk

`func (o *ApPortStatusOpenApiVO) GetVoipStateOk() (*int32, bool)`

GetVoipStateOk returns a tuple with the VoipState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVoipState

`func (o *ApPortStatusOpenApiVO) SetVoipState(v int32)`

SetVoipState sets VoipState field to given value.

### HasVoipState

`func (o *ApPortStatusOpenApiVO) HasVoipState() bool`

HasVoipState returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


