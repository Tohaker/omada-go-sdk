# OsgStormCtrlLimitRangeVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BroadcastMaxMbps** | Pointer to **int32** | Maximum broadcast storm control rate in Mbps. | [optional] 
**BroadcastMinMbps** | Pointer to **int32** | Minimum broadcast storm control rate in Mbps. | [optional] 
**MulticastMaxMbps** | Pointer to **int32** | Maximum multicast storm control rate in Mbps. | [optional] 
**MulticastMinMbps** | Pointer to **int32** | Minimum multicast storm control rate in Mbps. | [optional] 
**UnknownUnicastMaxMbps** | Pointer to **int32** | Maximum unknown-unicast storm control rate in Mbps. | [optional] 
**UnknownUnicastMinMbps** | Pointer to **int32** | Minimum unknown-unicast storm control rate in Mbps. | [optional] 

## Methods

### NewOsgStormCtrlLimitRangeVO

`func NewOsgStormCtrlLimitRangeVO() *OsgStormCtrlLimitRangeVO`

NewOsgStormCtrlLimitRangeVO instantiates a new OsgStormCtrlLimitRangeVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOsgStormCtrlLimitRangeVOWithDefaults

`func NewOsgStormCtrlLimitRangeVOWithDefaults() *OsgStormCtrlLimitRangeVO`

NewOsgStormCtrlLimitRangeVOWithDefaults instantiates a new OsgStormCtrlLimitRangeVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBroadcastMaxMbps

`func (o *OsgStormCtrlLimitRangeVO) GetBroadcastMaxMbps() int32`

GetBroadcastMaxMbps returns the BroadcastMaxMbps field if non-nil, zero value otherwise.

### GetBroadcastMaxMbpsOk

`func (o *OsgStormCtrlLimitRangeVO) GetBroadcastMaxMbpsOk() (*int32, bool)`

GetBroadcastMaxMbpsOk returns a tuple with the BroadcastMaxMbps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBroadcastMaxMbps

`func (o *OsgStormCtrlLimitRangeVO) SetBroadcastMaxMbps(v int32)`

SetBroadcastMaxMbps sets BroadcastMaxMbps field to given value.

### HasBroadcastMaxMbps

`func (o *OsgStormCtrlLimitRangeVO) HasBroadcastMaxMbps() bool`

HasBroadcastMaxMbps returns a boolean if a field has been set.

### GetBroadcastMinMbps

`func (o *OsgStormCtrlLimitRangeVO) GetBroadcastMinMbps() int32`

GetBroadcastMinMbps returns the BroadcastMinMbps field if non-nil, zero value otherwise.

### GetBroadcastMinMbpsOk

`func (o *OsgStormCtrlLimitRangeVO) GetBroadcastMinMbpsOk() (*int32, bool)`

GetBroadcastMinMbpsOk returns a tuple with the BroadcastMinMbps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBroadcastMinMbps

`func (o *OsgStormCtrlLimitRangeVO) SetBroadcastMinMbps(v int32)`

SetBroadcastMinMbps sets BroadcastMinMbps field to given value.

### HasBroadcastMinMbps

`func (o *OsgStormCtrlLimitRangeVO) HasBroadcastMinMbps() bool`

HasBroadcastMinMbps returns a boolean if a field has been set.

### GetMulticastMaxMbps

`func (o *OsgStormCtrlLimitRangeVO) GetMulticastMaxMbps() int32`

GetMulticastMaxMbps returns the MulticastMaxMbps field if non-nil, zero value otherwise.

### GetMulticastMaxMbpsOk

`func (o *OsgStormCtrlLimitRangeVO) GetMulticastMaxMbpsOk() (*int32, bool)`

GetMulticastMaxMbpsOk returns a tuple with the MulticastMaxMbps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMulticastMaxMbps

`func (o *OsgStormCtrlLimitRangeVO) SetMulticastMaxMbps(v int32)`

SetMulticastMaxMbps sets MulticastMaxMbps field to given value.

### HasMulticastMaxMbps

`func (o *OsgStormCtrlLimitRangeVO) HasMulticastMaxMbps() bool`

HasMulticastMaxMbps returns a boolean if a field has been set.

### GetMulticastMinMbps

`func (o *OsgStormCtrlLimitRangeVO) GetMulticastMinMbps() int32`

GetMulticastMinMbps returns the MulticastMinMbps field if non-nil, zero value otherwise.

### GetMulticastMinMbpsOk

`func (o *OsgStormCtrlLimitRangeVO) GetMulticastMinMbpsOk() (*int32, bool)`

GetMulticastMinMbpsOk returns a tuple with the MulticastMinMbps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMulticastMinMbps

`func (o *OsgStormCtrlLimitRangeVO) SetMulticastMinMbps(v int32)`

SetMulticastMinMbps sets MulticastMinMbps field to given value.

### HasMulticastMinMbps

`func (o *OsgStormCtrlLimitRangeVO) HasMulticastMinMbps() bool`

HasMulticastMinMbps returns a boolean if a field has been set.

### GetUnknownUnicastMaxMbps

`func (o *OsgStormCtrlLimitRangeVO) GetUnknownUnicastMaxMbps() int32`

GetUnknownUnicastMaxMbps returns the UnknownUnicastMaxMbps field if non-nil, zero value otherwise.

### GetUnknownUnicastMaxMbpsOk

`func (o *OsgStormCtrlLimitRangeVO) GetUnknownUnicastMaxMbpsOk() (*int32, bool)`

GetUnknownUnicastMaxMbpsOk returns a tuple with the UnknownUnicastMaxMbps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnknownUnicastMaxMbps

`func (o *OsgStormCtrlLimitRangeVO) SetUnknownUnicastMaxMbps(v int32)`

SetUnknownUnicastMaxMbps sets UnknownUnicastMaxMbps field to given value.

### HasUnknownUnicastMaxMbps

`func (o *OsgStormCtrlLimitRangeVO) HasUnknownUnicastMaxMbps() bool`

HasUnknownUnicastMaxMbps returns a boolean if a field has been set.

### GetUnknownUnicastMinMbps

`func (o *OsgStormCtrlLimitRangeVO) GetUnknownUnicastMinMbps() int32`

GetUnknownUnicastMinMbps returns the UnknownUnicastMinMbps field if non-nil, zero value otherwise.

### GetUnknownUnicastMinMbpsOk

`func (o *OsgStormCtrlLimitRangeVO) GetUnknownUnicastMinMbpsOk() (*int32, bool)`

GetUnknownUnicastMinMbpsOk returns a tuple with the UnknownUnicastMinMbps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnknownUnicastMinMbps

`func (o *OsgStormCtrlLimitRangeVO) SetUnknownUnicastMinMbps(v int32)`

SetUnknownUnicastMinMbps sets UnknownUnicastMinMbps field to given value.

### HasUnknownUnicastMinMbps

`func (o *OsgStormCtrlLimitRangeVO) HasUnknownUnicastMinMbps() bool`

HasUnknownUnicastMinMbps returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


