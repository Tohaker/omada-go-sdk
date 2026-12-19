# RepeatInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DayOfMonth** | Pointer to **[]int32** | Monthly: 1-31, multi-select | [optional] 
**DayOfYear** | Pointer to [**DayOfYearOpenApiVO**](DayOfYearOpenApiVO.md) | Yearly: day of the selected month, 1-31 | [optional] 
**RepeatEvery** | Pointer to **int32** | Repeat interval N. Daily 1-31; Weekly 1-2; Monthly 1-12; Yearly fixed 1 | [optional] 
**RepeatType** | Pointer to **int32** | Repeat type: 0-daily; 1-weekly; 2-monthly; 3-yearly. | [optional] 
**Weeks** | Pointer to **[]int32** | Weekly: 1-7 (Mon-Sun), multi-select | [optional] 

## Methods

### NewRepeatInfo

`func NewRepeatInfo() *RepeatInfo`

NewRepeatInfo instantiates a new RepeatInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRepeatInfoWithDefaults

`func NewRepeatInfoWithDefaults() *RepeatInfo`

NewRepeatInfoWithDefaults instantiates a new RepeatInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDayOfMonth

`func (o *RepeatInfo) GetDayOfMonth() []int32`

GetDayOfMonth returns the DayOfMonth field if non-nil, zero value otherwise.

### GetDayOfMonthOk

`func (o *RepeatInfo) GetDayOfMonthOk() (*[]int32, bool)`

GetDayOfMonthOk returns a tuple with the DayOfMonth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDayOfMonth

`func (o *RepeatInfo) SetDayOfMonth(v []int32)`

SetDayOfMonth sets DayOfMonth field to given value.

### HasDayOfMonth

`func (o *RepeatInfo) HasDayOfMonth() bool`

HasDayOfMonth returns a boolean if a field has been set.

### GetDayOfYear

`func (o *RepeatInfo) GetDayOfYear() DayOfYearOpenApiVO`

GetDayOfYear returns the DayOfYear field if non-nil, zero value otherwise.

### GetDayOfYearOk

`func (o *RepeatInfo) GetDayOfYearOk() (*DayOfYearOpenApiVO, bool)`

GetDayOfYearOk returns a tuple with the DayOfYear field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDayOfYear

`func (o *RepeatInfo) SetDayOfYear(v DayOfYearOpenApiVO)`

SetDayOfYear sets DayOfYear field to given value.

### HasDayOfYear

`func (o *RepeatInfo) HasDayOfYear() bool`

HasDayOfYear returns a boolean if a field has been set.

### GetRepeatEvery

`func (o *RepeatInfo) GetRepeatEvery() int32`

GetRepeatEvery returns the RepeatEvery field if non-nil, zero value otherwise.

### GetRepeatEveryOk

`func (o *RepeatInfo) GetRepeatEveryOk() (*int32, bool)`

GetRepeatEveryOk returns a tuple with the RepeatEvery field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepeatEvery

`func (o *RepeatInfo) SetRepeatEvery(v int32)`

SetRepeatEvery sets RepeatEvery field to given value.

### HasRepeatEvery

`func (o *RepeatInfo) HasRepeatEvery() bool`

HasRepeatEvery returns a boolean if a field has been set.

### GetRepeatType

`func (o *RepeatInfo) GetRepeatType() int32`

GetRepeatType returns the RepeatType field if non-nil, zero value otherwise.

### GetRepeatTypeOk

`func (o *RepeatInfo) GetRepeatTypeOk() (*int32, bool)`

GetRepeatTypeOk returns a tuple with the RepeatType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepeatType

`func (o *RepeatInfo) SetRepeatType(v int32)`

SetRepeatType sets RepeatType field to given value.

### HasRepeatType

`func (o *RepeatInfo) HasRepeatType() bool`

HasRepeatType returns a boolean if a field has been set.

### GetWeeks

`func (o *RepeatInfo) GetWeeks() []int32`

GetWeeks returns the Weeks field if non-nil, zero value otherwise.

### GetWeeksOk

`func (o *RepeatInfo) GetWeeksOk() (*[]int32, bool)`

GetWeeksOk returns a tuple with the Weeks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWeeks

`func (o *RepeatInfo) SetWeeks(v []int32)`

SetWeeks sets Weeks field to given value.

### HasWeeks

`func (o *RepeatInfo) HasWeeks() bool`

HasWeeks returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


