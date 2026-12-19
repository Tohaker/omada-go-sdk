# ScheduleTime

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Date** | Pointer to [**ScheduleDateOpenApiVO**](ScheduleDateOpenApiVO.md) | Date of the schedule | [optional] 
**RepeatInfo** | Pointer to [**RepeatInfo**](RepeatInfo.md) | Execution info, refer to repeatType semantics | [optional] 
**ScheduleType** | Pointer to **int32** | 0: scheduled (single); 1: repeat. Advance only | [optional] 
**Times** | Pointer to [**[]FwUpgradeTimeWindow**](FwUpgradeTimeWindow.md) | Execution time windows, up to 3, cannot cross day | [optional] 

## Methods

### NewScheduleTime

`func NewScheduleTime() *ScheduleTime`

NewScheduleTime instantiates a new ScheduleTime object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduleTimeWithDefaults

`func NewScheduleTimeWithDefaults() *ScheduleTime`

NewScheduleTimeWithDefaults instantiates a new ScheduleTime object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDate

`func (o *ScheduleTime) GetDate() ScheduleDateOpenApiVO`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *ScheduleTime) GetDateOk() (*ScheduleDateOpenApiVO, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *ScheduleTime) SetDate(v ScheduleDateOpenApiVO)`

SetDate sets Date field to given value.

### HasDate

`func (o *ScheduleTime) HasDate() bool`

HasDate returns a boolean if a field has been set.

### GetRepeatInfo

`func (o *ScheduleTime) GetRepeatInfo() RepeatInfo`

GetRepeatInfo returns the RepeatInfo field if non-nil, zero value otherwise.

### GetRepeatInfoOk

`func (o *ScheduleTime) GetRepeatInfoOk() (*RepeatInfo, bool)`

GetRepeatInfoOk returns a tuple with the RepeatInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepeatInfo

`func (o *ScheduleTime) SetRepeatInfo(v RepeatInfo)`

SetRepeatInfo sets RepeatInfo field to given value.

### HasRepeatInfo

`func (o *ScheduleTime) HasRepeatInfo() bool`

HasRepeatInfo returns a boolean if a field has been set.

### GetScheduleType

`func (o *ScheduleTime) GetScheduleType() int32`

GetScheduleType returns the ScheduleType field if non-nil, zero value otherwise.

### GetScheduleTypeOk

`func (o *ScheduleTime) GetScheduleTypeOk() (*int32, bool)`

GetScheduleTypeOk returns a tuple with the ScheduleType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScheduleType

`func (o *ScheduleTime) SetScheduleType(v int32)`

SetScheduleType sets ScheduleType field to given value.

### HasScheduleType

`func (o *ScheduleTime) HasScheduleType() bool`

HasScheduleType returns a boolean if a field has been set.

### GetTimes

`func (o *ScheduleTime) GetTimes() []FwUpgradeTimeWindow`

GetTimes returns the Times field if non-nil, zero value otherwise.

### GetTimesOk

`func (o *ScheduleTime) GetTimesOk() (*[]FwUpgradeTimeWindow, bool)`

GetTimesOk returns a tuple with the Times field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimes

`func (o *ScheduleTime) SetTimes(v []FwUpgradeTimeWindow)`

SetTimes sets Times field to given value.

### HasTimes

`func (o *ScheduleTime) HasTimes() bool`

HasTimes returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


