# HealthStatVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Calculating** | Pointer to **int32** | The number of devices whose health status is being calculated | [optional] 
**Disconnected** | Pointer to **int32** | The number of disconnected devices | [optional] 
**Fair** | Pointer to **int32** | The number of devices whose health status is fair | [optional] 
**Good** | Pointer to **int32** | The number of devices whose health status is good | [optional] 
**NoData** | Pointer to **int32** | The number of devices whose health status is noData | [optional] 
**Poor** | Pointer to **int32** | The number of devices whose health status is poor | [optional] 

## Methods

### NewHealthStatVO

`func NewHealthStatVO() *HealthStatVO`

NewHealthStatVO instantiates a new HealthStatVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHealthStatVOWithDefaults

`func NewHealthStatVOWithDefaults() *HealthStatVO`

NewHealthStatVOWithDefaults instantiates a new HealthStatVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCalculating

`func (o *HealthStatVO) GetCalculating() int32`

GetCalculating returns the Calculating field if non-nil, zero value otherwise.

### GetCalculatingOk

`func (o *HealthStatVO) GetCalculatingOk() (*int32, bool)`

GetCalculatingOk returns a tuple with the Calculating field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCalculating

`func (o *HealthStatVO) SetCalculating(v int32)`

SetCalculating sets Calculating field to given value.

### HasCalculating

`func (o *HealthStatVO) HasCalculating() bool`

HasCalculating returns a boolean if a field has been set.

### GetDisconnected

`func (o *HealthStatVO) GetDisconnected() int32`

GetDisconnected returns the Disconnected field if non-nil, zero value otherwise.

### GetDisconnectedOk

`func (o *HealthStatVO) GetDisconnectedOk() (*int32, bool)`

GetDisconnectedOk returns a tuple with the Disconnected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisconnected

`func (o *HealthStatVO) SetDisconnected(v int32)`

SetDisconnected sets Disconnected field to given value.

### HasDisconnected

`func (o *HealthStatVO) HasDisconnected() bool`

HasDisconnected returns a boolean if a field has been set.

### GetFair

`func (o *HealthStatVO) GetFair() int32`

GetFair returns the Fair field if non-nil, zero value otherwise.

### GetFairOk

`func (o *HealthStatVO) GetFairOk() (*int32, bool)`

GetFairOk returns a tuple with the Fair field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFair

`func (o *HealthStatVO) SetFair(v int32)`

SetFair sets Fair field to given value.

### HasFair

`func (o *HealthStatVO) HasFair() bool`

HasFair returns a boolean if a field has been set.

### GetGood

`func (o *HealthStatVO) GetGood() int32`

GetGood returns the Good field if non-nil, zero value otherwise.

### GetGoodOk

`func (o *HealthStatVO) GetGoodOk() (*int32, bool)`

GetGoodOk returns a tuple with the Good field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGood

`func (o *HealthStatVO) SetGood(v int32)`

SetGood sets Good field to given value.

### HasGood

`func (o *HealthStatVO) HasGood() bool`

HasGood returns a boolean if a field has been set.

### GetNoData

`func (o *HealthStatVO) GetNoData() int32`

GetNoData returns the NoData field if non-nil, zero value otherwise.

### GetNoDataOk

`func (o *HealthStatVO) GetNoDataOk() (*int32, bool)`

GetNoDataOk returns a tuple with the NoData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNoData

`func (o *HealthStatVO) SetNoData(v int32)`

SetNoData sets NoData field to given value.

### HasNoData

`func (o *HealthStatVO) HasNoData() bool`

HasNoData returns a boolean if a field has been set.

### GetPoor

`func (o *HealthStatVO) GetPoor() int32`

GetPoor returns the Poor field if non-nil, zero value otherwise.

### GetPoorOk

`func (o *HealthStatVO) GetPoorOk() (*int32, bool)`

GetPoorOk returns a tuple with the Poor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoor

`func (o *HealthStatVO) SetPoor(v int32)`

SetPoor sets Poor field to given value.

### HasPoor

`func (o *HealthStatVO) HasPoor() bool`

HasPoor returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


