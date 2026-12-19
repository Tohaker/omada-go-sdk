# OsgPortBandCtrlVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EgressEnable** | **bool** | Egress bandwidth control enabled status. | 
**EgressLimit** | Pointer to **int32** | Egress bandwidth limit in Mbps. | [optional] 
**EgressUnit** | Pointer to **int32** | Egress bandwidth limit unit, allowed value: 2 (Mbps). | [optional] 
**IngressEnable** | **bool** | Ingress bandwidth control enabled status. | 
**IngressLimit** | Pointer to **int32** | Ingress bandwidth limit in Mbps. | [optional] 
**IngressUnit** | Pointer to **int32** | Ingress bandwidth limit unit, allowed value: 2 (Mbps). | [optional] 
**LimitRange** | Pointer to [**[]BandCtrlLimitRangeVO**](BandCtrlLimitRangeVO.md) | Supported bandwidth limit ranges. | [optional] 
**UnitSupport** | Pointer to **[]int32** | Supported bandwidth units, 1: kbps, 2: Mbps. | [optional] 

## Methods

### NewOsgPortBandCtrlVO

`func NewOsgPortBandCtrlVO(egressEnable bool, ingressEnable bool, ) *OsgPortBandCtrlVO`

NewOsgPortBandCtrlVO instantiates a new OsgPortBandCtrlVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOsgPortBandCtrlVOWithDefaults

`func NewOsgPortBandCtrlVOWithDefaults() *OsgPortBandCtrlVO`

NewOsgPortBandCtrlVOWithDefaults instantiates a new OsgPortBandCtrlVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEgressEnable

`func (o *OsgPortBandCtrlVO) GetEgressEnable() bool`

GetEgressEnable returns the EgressEnable field if non-nil, zero value otherwise.

### GetEgressEnableOk

`func (o *OsgPortBandCtrlVO) GetEgressEnableOk() (*bool, bool)`

GetEgressEnableOk returns a tuple with the EgressEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEgressEnable

`func (o *OsgPortBandCtrlVO) SetEgressEnable(v bool)`

SetEgressEnable sets EgressEnable field to given value.


### GetEgressLimit

`func (o *OsgPortBandCtrlVO) GetEgressLimit() int32`

GetEgressLimit returns the EgressLimit field if non-nil, zero value otherwise.

### GetEgressLimitOk

`func (o *OsgPortBandCtrlVO) GetEgressLimitOk() (*int32, bool)`

GetEgressLimitOk returns a tuple with the EgressLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEgressLimit

`func (o *OsgPortBandCtrlVO) SetEgressLimit(v int32)`

SetEgressLimit sets EgressLimit field to given value.

### HasEgressLimit

`func (o *OsgPortBandCtrlVO) HasEgressLimit() bool`

HasEgressLimit returns a boolean if a field has been set.

### GetEgressUnit

`func (o *OsgPortBandCtrlVO) GetEgressUnit() int32`

GetEgressUnit returns the EgressUnit field if non-nil, zero value otherwise.

### GetEgressUnitOk

`func (o *OsgPortBandCtrlVO) GetEgressUnitOk() (*int32, bool)`

GetEgressUnitOk returns a tuple with the EgressUnit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEgressUnit

`func (o *OsgPortBandCtrlVO) SetEgressUnit(v int32)`

SetEgressUnit sets EgressUnit field to given value.

### HasEgressUnit

`func (o *OsgPortBandCtrlVO) HasEgressUnit() bool`

HasEgressUnit returns a boolean if a field has been set.

### GetIngressEnable

`func (o *OsgPortBandCtrlVO) GetIngressEnable() bool`

GetIngressEnable returns the IngressEnable field if non-nil, zero value otherwise.

### GetIngressEnableOk

`func (o *OsgPortBandCtrlVO) GetIngressEnableOk() (*bool, bool)`

GetIngressEnableOk returns a tuple with the IngressEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIngressEnable

`func (o *OsgPortBandCtrlVO) SetIngressEnable(v bool)`

SetIngressEnable sets IngressEnable field to given value.


### GetIngressLimit

`func (o *OsgPortBandCtrlVO) GetIngressLimit() int32`

GetIngressLimit returns the IngressLimit field if non-nil, zero value otherwise.

### GetIngressLimitOk

`func (o *OsgPortBandCtrlVO) GetIngressLimitOk() (*int32, bool)`

GetIngressLimitOk returns a tuple with the IngressLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIngressLimit

`func (o *OsgPortBandCtrlVO) SetIngressLimit(v int32)`

SetIngressLimit sets IngressLimit field to given value.

### HasIngressLimit

`func (o *OsgPortBandCtrlVO) HasIngressLimit() bool`

HasIngressLimit returns a boolean if a field has been set.

### GetIngressUnit

`func (o *OsgPortBandCtrlVO) GetIngressUnit() int32`

GetIngressUnit returns the IngressUnit field if non-nil, zero value otherwise.

### GetIngressUnitOk

`func (o *OsgPortBandCtrlVO) GetIngressUnitOk() (*int32, bool)`

GetIngressUnitOk returns a tuple with the IngressUnit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIngressUnit

`func (o *OsgPortBandCtrlVO) SetIngressUnit(v int32)`

SetIngressUnit sets IngressUnit field to given value.

### HasIngressUnit

`func (o *OsgPortBandCtrlVO) HasIngressUnit() bool`

HasIngressUnit returns a boolean if a field has been set.

### GetLimitRange

`func (o *OsgPortBandCtrlVO) GetLimitRange() []BandCtrlLimitRangeVO`

GetLimitRange returns the LimitRange field if non-nil, zero value otherwise.

### GetLimitRangeOk

`func (o *OsgPortBandCtrlVO) GetLimitRangeOk() (*[]BandCtrlLimitRangeVO, bool)`

GetLimitRangeOk returns a tuple with the LimitRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimitRange

`func (o *OsgPortBandCtrlVO) SetLimitRange(v []BandCtrlLimitRangeVO)`

SetLimitRange sets LimitRange field to given value.

### HasLimitRange

`func (o *OsgPortBandCtrlVO) HasLimitRange() bool`

HasLimitRange returns a boolean if a field has been set.

### GetUnitSupport

`func (o *OsgPortBandCtrlVO) GetUnitSupport() []int32`

GetUnitSupport returns the UnitSupport field if non-nil, zero value otherwise.

### GetUnitSupportOk

`func (o *OsgPortBandCtrlVO) GetUnitSupportOk() (*[]int32, bool)`

GetUnitSupportOk returns a tuple with the UnitSupport field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnitSupport

`func (o *OsgPortBandCtrlVO) SetUnitSupport(v []int32)`

SetUnitSupport sets UnitSupport field to given value.

### HasUnitSupport

`func (o *OsgPortBandCtrlVO) HasUnitSupport() bool`

HasUnitSupport returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


