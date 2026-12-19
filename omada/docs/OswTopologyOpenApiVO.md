# OswTopologyOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DownlinkList** | Pointer to [**[]OswDownlinkVO**](OswDownlinkVO.md) | Downlink Omada device list | [optional] 
**StpLinkList** | Pointer to [**[]OswDownlinkVO**](OswDownlinkVO.md) | STP Blocked Link Omada device list | [optional] 
**Uplink** | Pointer to [**OswUplinkVO**](OswUplinkVO.md) | Uplink Omada device | [optional] 
**UplinkPort** | Pointer to **int32** | Uplink port | [optional] 
**UplinkStPort** | Pointer to **string** | Uplink standard port,unit/slot/port | [optional] 

## Methods

### NewOswTopologyOpenApiVO

`func NewOswTopologyOpenApiVO() *OswTopologyOpenApiVO`

NewOswTopologyOpenApiVO instantiates a new OswTopologyOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOswTopologyOpenApiVOWithDefaults

`func NewOswTopologyOpenApiVOWithDefaults() *OswTopologyOpenApiVO`

NewOswTopologyOpenApiVOWithDefaults instantiates a new OswTopologyOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDownlinkList

`func (o *OswTopologyOpenApiVO) GetDownlinkList() []OswDownlinkVO`

GetDownlinkList returns the DownlinkList field if non-nil, zero value otherwise.

### GetDownlinkListOk

`func (o *OswTopologyOpenApiVO) GetDownlinkListOk() (*[]OswDownlinkVO, bool)`

GetDownlinkListOk returns a tuple with the DownlinkList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownlinkList

`func (o *OswTopologyOpenApiVO) SetDownlinkList(v []OswDownlinkVO)`

SetDownlinkList sets DownlinkList field to given value.

### HasDownlinkList

`func (o *OswTopologyOpenApiVO) HasDownlinkList() bool`

HasDownlinkList returns a boolean if a field has been set.

### GetStpLinkList

`func (o *OswTopologyOpenApiVO) GetStpLinkList() []OswDownlinkVO`

GetStpLinkList returns the StpLinkList field if non-nil, zero value otherwise.

### GetStpLinkListOk

`func (o *OswTopologyOpenApiVO) GetStpLinkListOk() (*[]OswDownlinkVO, bool)`

GetStpLinkListOk returns a tuple with the StpLinkList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStpLinkList

`func (o *OswTopologyOpenApiVO) SetStpLinkList(v []OswDownlinkVO)`

SetStpLinkList sets StpLinkList field to given value.

### HasStpLinkList

`func (o *OswTopologyOpenApiVO) HasStpLinkList() bool`

HasStpLinkList returns a boolean if a field has been set.

### GetUplink

`func (o *OswTopologyOpenApiVO) GetUplink() OswUplinkVO`

GetUplink returns the Uplink field if non-nil, zero value otherwise.

### GetUplinkOk

`func (o *OswTopologyOpenApiVO) GetUplinkOk() (*OswUplinkVO, bool)`

GetUplinkOk returns a tuple with the Uplink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUplink

`func (o *OswTopologyOpenApiVO) SetUplink(v OswUplinkVO)`

SetUplink sets Uplink field to given value.

### HasUplink

`func (o *OswTopologyOpenApiVO) HasUplink() bool`

HasUplink returns a boolean if a field has been set.

### GetUplinkPort

`func (o *OswTopologyOpenApiVO) GetUplinkPort() int32`

GetUplinkPort returns the UplinkPort field if non-nil, zero value otherwise.

### GetUplinkPortOk

`func (o *OswTopologyOpenApiVO) GetUplinkPortOk() (*int32, bool)`

GetUplinkPortOk returns a tuple with the UplinkPort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUplinkPort

`func (o *OswTopologyOpenApiVO) SetUplinkPort(v int32)`

SetUplinkPort sets UplinkPort field to given value.

### HasUplinkPort

`func (o *OswTopologyOpenApiVO) HasUplinkPort() bool`

HasUplinkPort returns a boolean if a field has been set.

### GetUplinkStPort

`func (o *OswTopologyOpenApiVO) GetUplinkStPort() string`

GetUplinkStPort returns the UplinkStPort field if non-nil, zero value otherwise.

### GetUplinkStPortOk

`func (o *OswTopologyOpenApiVO) GetUplinkStPortOk() (*string, bool)`

GetUplinkStPortOk returns a tuple with the UplinkStPort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUplinkStPort

`func (o *OswTopologyOpenApiVO) SetUplinkStPort(v string)`

SetUplinkStPort sets UplinkStPort field to given value.

### HasUplinkStPort

`func (o *OswTopologyOpenApiVO) HasUplinkStPort() bool`

HasUplinkStPort returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


