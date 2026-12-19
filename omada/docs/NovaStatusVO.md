# NovaStatusVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Available** | Pointer to **int64** | Available links. | [optional] 
**CloudAccessEnabled** | Pointer to **bool** | Whether cloud access enabled; true: enable, false: disable. | [optional] 
**Status** | **bool** | Nova VPN Status; true: enable, false: disable. | 

## Methods

### NewNovaStatusVO

`func NewNovaStatusVO(status bool, ) *NovaStatusVO`

NewNovaStatusVO instantiates a new NovaStatusVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNovaStatusVOWithDefaults

`func NewNovaStatusVOWithDefaults() *NovaStatusVO`

NewNovaStatusVOWithDefaults instantiates a new NovaStatusVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAvailable

`func (o *NovaStatusVO) GetAvailable() int64`

GetAvailable returns the Available field if non-nil, zero value otherwise.

### GetAvailableOk

`func (o *NovaStatusVO) GetAvailableOk() (*int64, bool)`

GetAvailableOk returns a tuple with the Available field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvailable

`func (o *NovaStatusVO) SetAvailable(v int64)`

SetAvailable sets Available field to given value.

### HasAvailable

`func (o *NovaStatusVO) HasAvailable() bool`

HasAvailable returns a boolean if a field has been set.

### GetCloudAccessEnabled

`func (o *NovaStatusVO) GetCloudAccessEnabled() bool`

GetCloudAccessEnabled returns the CloudAccessEnabled field if non-nil, zero value otherwise.

### GetCloudAccessEnabledOk

`func (o *NovaStatusVO) GetCloudAccessEnabledOk() (*bool, bool)`

GetCloudAccessEnabledOk returns a tuple with the CloudAccessEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudAccessEnabled

`func (o *NovaStatusVO) SetCloudAccessEnabled(v bool)`

SetCloudAccessEnabled sets CloudAccessEnabled field to given value.

### HasCloudAccessEnabled

`func (o *NovaStatusVO) HasCloudAccessEnabled() bool`

HasCloudAccessEnabled returns a boolean if a field has been set.

### GetStatus

`func (o *NovaStatusVO) GetStatus() bool`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *NovaStatusVO) GetStatusOk() (*bool, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *NovaStatusVO) SetStatus(v bool)`

SetStatus sets Status field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


