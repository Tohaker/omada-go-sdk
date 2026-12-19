# FwUpgradeStatsOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FailedCount** | Pointer to **int32** | Failed update task count. | [optional] 
**FailedRate** | Pointer to **int32** | Failed rate, maximum equals 100. | [optional] 
**PendingCount** | Pointer to **int32** | Pending update task count. | [optional] 
**PendingRate** | Pointer to **int32** | Pending rate, maximum equals 100. | [optional] 
**SkipCount** | Pointer to **int32** | Skipped update task count. | [optional] 
**SkipRate** | Pointer to **int32** | Skipped rate, maximum equals 100. | [optional] 
**SuccessCount** | Pointer to **int32** | Successful update task count. | [optional] 
**SuccessRate** | Pointer to **int32** | Successful rate, maximum equals 100. | [optional] 

## Methods

### NewFwUpgradeStatsOpenApiVO

`func NewFwUpgradeStatsOpenApiVO() *FwUpgradeStatsOpenApiVO`

NewFwUpgradeStatsOpenApiVO instantiates a new FwUpgradeStatsOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFwUpgradeStatsOpenApiVOWithDefaults

`func NewFwUpgradeStatsOpenApiVOWithDefaults() *FwUpgradeStatsOpenApiVO`

NewFwUpgradeStatsOpenApiVOWithDefaults instantiates a new FwUpgradeStatsOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFailedCount

`func (o *FwUpgradeStatsOpenApiVO) GetFailedCount() int32`

GetFailedCount returns the FailedCount field if non-nil, zero value otherwise.

### GetFailedCountOk

`func (o *FwUpgradeStatsOpenApiVO) GetFailedCountOk() (*int32, bool)`

GetFailedCountOk returns a tuple with the FailedCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailedCount

`func (o *FwUpgradeStatsOpenApiVO) SetFailedCount(v int32)`

SetFailedCount sets FailedCount field to given value.

### HasFailedCount

`func (o *FwUpgradeStatsOpenApiVO) HasFailedCount() bool`

HasFailedCount returns a boolean if a field has been set.

### GetFailedRate

`func (o *FwUpgradeStatsOpenApiVO) GetFailedRate() int32`

GetFailedRate returns the FailedRate field if non-nil, zero value otherwise.

### GetFailedRateOk

`func (o *FwUpgradeStatsOpenApiVO) GetFailedRateOk() (*int32, bool)`

GetFailedRateOk returns a tuple with the FailedRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailedRate

`func (o *FwUpgradeStatsOpenApiVO) SetFailedRate(v int32)`

SetFailedRate sets FailedRate field to given value.

### HasFailedRate

`func (o *FwUpgradeStatsOpenApiVO) HasFailedRate() bool`

HasFailedRate returns a boolean if a field has been set.

### GetPendingCount

`func (o *FwUpgradeStatsOpenApiVO) GetPendingCount() int32`

GetPendingCount returns the PendingCount field if non-nil, zero value otherwise.

### GetPendingCountOk

`func (o *FwUpgradeStatsOpenApiVO) GetPendingCountOk() (*int32, bool)`

GetPendingCountOk returns a tuple with the PendingCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPendingCount

`func (o *FwUpgradeStatsOpenApiVO) SetPendingCount(v int32)`

SetPendingCount sets PendingCount field to given value.

### HasPendingCount

`func (o *FwUpgradeStatsOpenApiVO) HasPendingCount() bool`

HasPendingCount returns a boolean if a field has been set.

### GetPendingRate

`func (o *FwUpgradeStatsOpenApiVO) GetPendingRate() int32`

GetPendingRate returns the PendingRate field if non-nil, zero value otherwise.

### GetPendingRateOk

`func (o *FwUpgradeStatsOpenApiVO) GetPendingRateOk() (*int32, bool)`

GetPendingRateOk returns a tuple with the PendingRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPendingRate

`func (o *FwUpgradeStatsOpenApiVO) SetPendingRate(v int32)`

SetPendingRate sets PendingRate field to given value.

### HasPendingRate

`func (o *FwUpgradeStatsOpenApiVO) HasPendingRate() bool`

HasPendingRate returns a boolean if a field has been set.

### GetSkipCount

`func (o *FwUpgradeStatsOpenApiVO) GetSkipCount() int32`

GetSkipCount returns the SkipCount field if non-nil, zero value otherwise.

### GetSkipCountOk

`func (o *FwUpgradeStatsOpenApiVO) GetSkipCountOk() (*int32, bool)`

GetSkipCountOk returns a tuple with the SkipCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipCount

`func (o *FwUpgradeStatsOpenApiVO) SetSkipCount(v int32)`

SetSkipCount sets SkipCount field to given value.

### HasSkipCount

`func (o *FwUpgradeStatsOpenApiVO) HasSkipCount() bool`

HasSkipCount returns a boolean if a field has been set.

### GetSkipRate

`func (o *FwUpgradeStatsOpenApiVO) GetSkipRate() int32`

GetSkipRate returns the SkipRate field if non-nil, zero value otherwise.

### GetSkipRateOk

`func (o *FwUpgradeStatsOpenApiVO) GetSkipRateOk() (*int32, bool)`

GetSkipRateOk returns a tuple with the SkipRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipRate

`func (o *FwUpgradeStatsOpenApiVO) SetSkipRate(v int32)`

SetSkipRate sets SkipRate field to given value.

### HasSkipRate

`func (o *FwUpgradeStatsOpenApiVO) HasSkipRate() bool`

HasSkipRate returns a boolean if a field has been set.

### GetSuccessCount

`func (o *FwUpgradeStatsOpenApiVO) GetSuccessCount() int32`

GetSuccessCount returns the SuccessCount field if non-nil, zero value otherwise.

### GetSuccessCountOk

`func (o *FwUpgradeStatsOpenApiVO) GetSuccessCountOk() (*int32, bool)`

GetSuccessCountOk returns a tuple with the SuccessCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuccessCount

`func (o *FwUpgradeStatsOpenApiVO) SetSuccessCount(v int32)`

SetSuccessCount sets SuccessCount field to given value.

### HasSuccessCount

`func (o *FwUpgradeStatsOpenApiVO) HasSuccessCount() bool`

HasSuccessCount returns a boolean if a field has been set.

### GetSuccessRate

`func (o *FwUpgradeStatsOpenApiVO) GetSuccessRate() int32`

GetSuccessRate returns the SuccessRate field if non-nil, zero value otherwise.

### GetSuccessRateOk

`func (o *FwUpgradeStatsOpenApiVO) GetSuccessRateOk() (*int32, bool)`

GetSuccessRateOk returns a tuple with the SuccessRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuccessRate

`func (o *FwUpgradeStatsOpenApiVO) SetSuccessRate(v int32)`

SetSuccessRate sets SuccessRate field to given value.

### HasSuccessRate

`func (o *FwUpgradeStatsOpenApiVO) HasSuccessRate() bool`

HasSuccessRate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


