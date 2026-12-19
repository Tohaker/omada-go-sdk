# OsgPortBandCtrlOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EgressEnable** | **bool** | Egress enable status | 
**EgressLimit** | Pointer to **int32** | EgressLimit | [optional] 
**IngressEnable** | **bool** | Ingress enable status | 
**IngressLimit** | Pointer to **int32** | IngressLimit | [optional] 

## Methods

### NewOsgPortBandCtrlOpenApiVO

`func NewOsgPortBandCtrlOpenApiVO(egressEnable bool, ingressEnable bool, ) *OsgPortBandCtrlOpenApiVO`

NewOsgPortBandCtrlOpenApiVO instantiates a new OsgPortBandCtrlOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOsgPortBandCtrlOpenApiVOWithDefaults

`func NewOsgPortBandCtrlOpenApiVOWithDefaults() *OsgPortBandCtrlOpenApiVO`

NewOsgPortBandCtrlOpenApiVOWithDefaults instantiates a new OsgPortBandCtrlOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEgressEnable

`func (o *OsgPortBandCtrlOpenApiVO) GetEgressEnable() bool`

GetEgressEnable returns the EgressEnable field if non-nil, zero value otherwise.

### GetEgressEnableOk

`func (o *OsgPortBandCtrlOpenApiVO) GetEgressEnableOk() (*bool, bool)`

GetEgressEnableOk returns a tuple with the EgressEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEgressEnable

`func (o *OsgPortBandCtrlOpenApiVO) SetEgressEnable(v bool)`

SetEgressEnable sets EgressEnable field to given value.


### GetEgressLimit

`func (o *OsgPortBandCtrlOpenApiVO) GetEgressLimit() int32`

GetEgressLimit returns the EgressLimit field if non-nil, zero value otherwise.

### GetEgressLimitOk

`func (o *OsgPortBandCtrlOpenApiVO) GetEgressLimitOk() (*int32, bool)`

GetEgressLimitOk returns a tuple with the EgressLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEgressLimit

`func (o *OsgPortBandCtrlOpenApiVO) SetEgressLimit(v int32)`

SetEgressLimit sets EgressLimit field to given value.

### HasEgressLimit

`func (o *OsgPortBandCtrlOpenApiVO) HasEgressLimit() bool`

HasEgressLimit returns a boolean if a field has been set.

### GetIngressEnable

`func (o *OsgPortBandCtrlOpenApiVO) GetIngressEnable() bool`

GetIngressEnable returns the IngressEnable field if non-nil, zero value otherwise.

### GetIngressEnableOk

`func (o *OsgPortBandCtrlOpenApiVO) GetIngressEnableOk() (*bool, bool)`

GetIngressEnableOk returns a tuple with the IngressEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIngressEnable

`func (o *OsgPortBandCtrlOpenApiVO) SetIngressEnable(v bool)`

SetIngressEnable sets IngressEnable field to given value.


### GetIngressLimit

`func (o *OsgPortBandCtrlOpenApiVO) GetIngressLimit() int32`

GetIngressLimit returns the IngressLimit field if non-nil, zero value otherwise.

### GetIngressLimitOk

`func (o *OsgPortBandCtrlOpenApiVO) GetIngressLimitOk() (*int32, bool)`

GetIngressLimitOk returns a tuple with the IngressLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIngressLimit

`func (o *OsgPortBandCtrlOpenApiVO) SetIngressLimit(v int32)`

SetIngressLimit sets IngressLimit field to given value.

### HasIngressLimit

`func (o *OsgPortBandCtrlOpenApiVO) HasIngressLimit() bool`

HasIngressLimit returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


