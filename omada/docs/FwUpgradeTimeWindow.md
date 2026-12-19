# FwUpgradeTimeWindow

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EndTime** | Pointer to [**TimeParamOpenApiVO**](TimeParamOpenApiVO.md) | End time in HH:mm (must be later than startTime, cannot cross day) | [optional] 
**StartTime** | Pointer to [**TimeParamOpenApiVO**](TimeParamOpenApiVO.md) | Start time in HH:mm | [optional] 

## Methods

### NewFwUpgradeTimeWindow

`func NewFwUpgradeTimeWindow() *FwUpgradeTimeWindow`

NewFwUpgradeTimeWindow instantiates a new FwUpgradeTimeWindow object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFwUpgradeTimeWindowWithDefaults

`func NewFwUpgradeTimeWindowWithDefaults() *FwUpgradeTimeWindow`

NewFwUpgradeTimeWindowWithDefaults instantiates a new FwUpgradeTimeWindow object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEndTime

`func (o *FwUpgradeTimeWindow) GetEndTime() TimeParamOpenApiVO`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *FwUpgradeTimeWindow) GetEndTimeOk() (*TimeParamOpenApiVO, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *FwUpgradeTimeWindow) SetEndTime(v TimeParamOpenApiVO)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *FwUpgradeTimeWindow) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.

### GetStartTime

`func (o *FwUpgradeTimeWindow) GetStartTime() TimeParamOpenApiVO`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *FwUpgradeTimeWindow) GetStartTimeOk() (*TimeParamOpenApiVO, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *FwUpgradeTimeWindow) SetStartTime(v TimeParamOpenApiVO)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *FwUpgradeTimeWindow) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


