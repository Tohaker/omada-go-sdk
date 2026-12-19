# UpdateSsidRateLimitOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClientRateLimit** | Pointer to [**RateLimitSettingOpenApiVO**](RateLimitSettingOpenApiVO.md) | Client rate limit config. | [optional] 
**SsidRateLimit** | Pointer to [**RateLimitSettingOpenApiVO**](RateLimitSettingOpenApiVO.md) | SSID rate limit config. | [optional] 

## Methods

### NewUpdateSsidRateLimitOpenApiVO

`func NewUpdateSsidRateLimitOpenApiVO() *UpdateSsidRateLimitOpenApiVO`

NewUpdateSsidRateLimitOpenApiVO instantiates a new UpdateSsidRateLimitOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateSsidRateLimitOpenApiVOWithDefaults

`func NewUpdateSsidRateLimitOpenApiVOWithDefaults() *UpdateSsidRateLimitOpenApiVO`

NewUpdateSsidRateLimitOpenApiVOWithDefaults instantiates a new UpdateSsidRateLimitOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClientRateLimit

`func (o *UpdateSsidRateLimitOpenApiVO) GetClientRateLimit() RateLimitSettingOpenApiVO`

GetClientRateLimit returns the ClientRateLimit field if non-nil, zero value otherwise.

### GetClientRateLimitOk

`func (o *UpdateSsidRateLimitOpenApiVO) GetClientRateLimitOk() (*RateLimitSettingOpenApiVO, bool)`

GetClientRateLimitOk returns a tuple with the ClientRateLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientRateLimit

`func (o *UpdateSsidRateLimitOpenApiVO) SetClientRateLimit(v RateLimitSettingOpenApiVO)`

SetClientRateLimit sets ClientRateLimit field to given value.

### HasClientRateLimit

`func (o *UpdateSsidRateLimitOpenApiVO) HasClientRateLimit() bool`

HasClientRateLimit returns a boolean if a field has been set.

### GetSsidRateLimit

`func (o *UpdateSsidRateLimitOpenApiVO) GetSsidRateLimit() RateLimitSettingOpenApiVO`

GetSsidRateLimit returns the SsidRateLimit field if non-nil, zero value otherwise.

### GetSsidRateLimitOk

`func (o *UpdateSsidRateLimitOpenApiVO) GetSsidRateLimitOk() (*RateLimitSettingOpenApiVO, bool)`

GetSsidRateLimitOk returns a tuple with the SsidRateLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSsidRateLimit

`func (o *UpdateSsidRateLimitOpenApiVO) SetSsidRateLimit(v RateLimitSettingOpenApiVO)`

SetSsidRateLimit sets SsidRateLimit field to given value.

### HasSsidRateLimit

`func (o *UpdateSsidRateLimitOpenApiVO) HasSsidRateLimit() bool`

HasSsidRateLimit returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


