# UpgradeTime

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Date** | Pointer to [**ScheduleDateOpenApiVO**](ScheduleDateOpenApiVO.md) | Upgrade date | [optional] 
**NextTime** | Pointer to **int64** | Next upgrade time | [optional] 
**RepeatInfo** | Pointer to [**RepeatInfo**](RepeatInfo.md) | Repeat information | [optional] 
**Times** | Pointer to [**[]FwUpgradeTimeWindow**](FwUpgradeTimeWindow.md) | Upgrade time window | [optional] 

## Methods

### NewUpgradeTime

`func NewUpgradeTime() *UpgradeTime`

NewUpgradeTime instantiates a new UpgradeTime object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpgradeTimeWithDefaults

`func NewUpgradeTimeWithDefaults() *UpgradeTime`

NewUpgradeTimeWithDefaults instantiates a new UpgradeTime object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDate

`func (o *UpgradeTime) GetDate() ScheduleDateOpenApiVO`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *UpgradeTime) GetDateOk() (*ScheduleDateOpenApiVO, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *UpgradeTime) SetDate(v ScheduleDateOpenApiVO)`

SetDate sets Date field to given value.

### HasDate

`func (o *UpgradeTime) HasDate() bool`

HasDate returns a boolean if a field has been set.

### GetNextTime

`func (o *UpgradeTime) GetNextTime() int64`

GetNextTime returns the NextTime field if non-nil, zero value otherwise.

### GetNextTimeOk

`func (o *UpgradeTime) GetNextTimeOk() (*int64, bool)`

GetNextTimeOk returns a tuple with the NextTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextTime

`func (o *UpgradeTime) SetNextTime(v int64)`

SetNextTime sets NextTime field to given value.

### HasNextTime

`func (o *UpgradeTime) HasNextTime() bool`

HasNextTime returns a boolean if a field has been set.

### GetRepeatInfo

`func (o *UpgradeTime) GetRepeatInfo() RepeatInfo`

GetRepeatInfo returns the RepeatInfo field if non-nil, zero value otherwise.

### GetRepeatInfoOk

`func (o *UpgradeTime) GetRepeatInfoOk() (*RepeatInfo, bool)`

GetRepeatInfoOk returns a tuple with the RepeatInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepeatInfo

`func (o *UpgradeTime) SetRepeatInfo(v RepeatInfo)`

SetRepeatInfo sets RepeatInfo field to given value.

### HasRepeatInfo

`func (o *UpgradeTime) HasRepeatInfo() bool`

HasRepeatInfo returns a boolean if a field has been set.

### GetTimes

`func (o *UpgradeTime) GetTimes() []FwUpgradeTimeWindow`

GetTimes returns the Times field if non-nil, zero value otherwise.

### GetTimesOk

`func (o *UpgradeTime) GetTimesOk() (*[]FwUpgradeTimeWindow, bool)`

GetTimesOk returns a tuple with the Times field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimes

`func (o *UpgradeTime) SetTimes(v []FwUpgradeTimeWindow)`

SetTimes sets Times field to given value.

### HasTimes

`func (o *UpgradeTime) HasTimes() bool`

HasTimes returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


