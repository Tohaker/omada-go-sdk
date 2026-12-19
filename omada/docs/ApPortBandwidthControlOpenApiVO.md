# ApPortBandwidthControlOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BandwidthControlEnable** | Pointer to **bool** | Whether bandwidth control is enabled. | [optional] 
**EgressRateLimit** | Pointer to [**ONUPortRateLimitVO**](ONUPortRateLimitVO.md) | Egress rate limit. | [optional] 
**IngressRateLimit** | Pointer to [**ONUPortRateLimitVO**](ONUPortRateLimitVO.md) | Ingress rate limit. | [optional] 
**SupportBandwidthControl** | Pointer to **bool** | Whether bandwidth control is supported. | [optional] 

## Methods

### NewApPortBandwidthControlOpenApiVO

`func NewApPortBandwidthControlOpenApiVO() *ApPortBandwidthControlOpenApiVO`

NewApPortBandwidthControlOpenApiVO instantiates a new ApPortBandwidthControlOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApPortBandwidthControlOpenApiVOWithDefaults

`func NewApPortBandwidthControlOpenApiVOWithDefaults() *ApPortBandwidthControlOpenApiVO`

NewApPortBandwidthControlOpenApiVOWithDefaults instantiates a new ApPortBandwidthControlOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBandwidthControlEnable

`func (o *ApPortBandwidthControlOpenApiVO) GetBandwidthControlEnable() bool`

GetBandwidthControlEnable returns the BandwidthControlEnable field if non-nil, zero value otherwise.

### GetBandwidthControlEnableOk

`func (o *ApPortBandwidthControlOpenApiVO) GetBandwidthControlEnableOk() (*bool, bool)`

GetBandwidthControlEnableOk returns a tuple with the BandwidthControlEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBandwidthControlEnable

`func (o *ApPortBandwidthControlOpenApiVO) SetBandwidthControlEnable(v bool)`

SetBandwidthControlEnable sets BandwidthControlEnable field to given value.

### HasBandwidthControlEnable

`func (o *ApPortBandwidthControlOpenApiVO) HasBandwidthControlEnable() bool`

HasBandwidthControlEnable returns a boolean if a field has been set.

### GetEgressRateLimit

`func (o *ApPortBandwidthControlOpenApiVO) GetEgressRateLimit() ONUPortRateLimitVO`

GetEgressRateLimit returns the EgressRateLimit field if non-nil, zero value otherwise.

### GetEgressRateLimitOk

`func (o *ApPortBandwidthControlOpenApiVO) GetEgressRateLimitOk() (*ONUPortRateLimitVO, bool)`

GetEgressRateLimitOk returns a tuple with the EgressRateLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEgressRateLimit

`func (o *ApPortBandwidthControlOpenApiVO) SetEgressRateLimit(v ONUPortRateLimitVO)`

SetEgressRateLimit sets EgressRateLimit field to given value.

### HasEgressRateLimit

`func (o *ApPortBandwidthControlOpenApiVO) HasEgressRateLimit() bool`

HasEgressRateLimit returns a boolean if a field has been set.

### GetIngressRateLimit

`func (o *ApPortBandwidthControlOpenApiVO) GetIngressRateLimit() ONUPortRateLimitVO`

GetIngressRateLimit returns the IngressRateLimit field if non-nil, zero value otherwise.

### GetIngressRateLimitOk

`func (o *ApPortBandwidthControlOpenApiVO) GetIngressRateLimitOk() (*ONUPortRateLimitVO, bool)`

GetIngressRateLimitOk returns a tuple with the IngressRateLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIngressRateLimit

`func (o *ApPortBandwidthControlOpenApiVO) SetIngressRateLimit(v ONUPortRateLimitVO)`

SetIngressRateLimit sets IngressRateLimit field to given value.

### HasIngressRateLimit

`func (o *ApPortBandwidthControlOpenApiVO) HasIngressRateLimit() bool`

HasIngressRateLimit returns a boolean if a field has been set.

### GetSupportBandwidthControl

`func (o *ApPortBandwidthControlOpenApiVO) GetSupportBandwidthControl() bool`

GetSupportBandwidthControl returns the SupportBandwidthControl field if non-nil, zero value otherwise.

### GetSupportBandwidthControlOk

`func (o *ApPortBandwidthControlOpenApiVO) GetSupportBandwidthControlOk() (*bool, bool)`

GetSupportBandwidthControlOk returns a tuple with the SupportBandwidthControl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportBandwidthControl

`func (o *ApPortBandwidthControlOpenApiVO) SetSupportBandwidthControl(v bool)`

SetSupportBandwidthControl sets SupportBandwidthControl field to given value.

### HasSupportBandwidthControl

`func (o *ApPortBandwidthControlOpenApiVO) HasSupportBandwidthControl() bool`

HasSupportBandwidthControl returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


