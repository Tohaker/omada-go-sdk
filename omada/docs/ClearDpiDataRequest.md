# ClearDpiDataRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EndTime** | **int64** | End timestamp, in seconds, such as 1682000000 | 
**StartTime** | **int64** | Start timestamp, in seconds, such as 1682000000 | 

## Methods

### NewClearDpiDataRequest

`func NewClearDpiDataRequest(endTime int64, startTime int64, ) *ClearDpiDataRequest`

NewClearDpiDataRequest instantiates a new ClearDpiDataRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClearDpiDataRequestWithDefaults

`func NewClearDpiDataRequestWithDefaults() *ClearDpiDataRequest`

NewClearDpiDataRequestWithDefaults instantiates a new ClearDpiDataRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEndTime

`func (o *ClearDpiDataRequest) GetEndTime() int64`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *ClearDpiDataRequest) GetEndTimeOk() (*int64, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *ClearDpiDataRequest) SetEndTime(v int64)`

SetEndTime sets EndTime field to given value.


### GetStartTime

`func (o *ClearDpiDataRequest) GetStartTime() int64`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *ClearDpiDataRequest) GetStartTimeOk() (*int64, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *ClearDpiDataRequest) SetStartTime(v int64)`

SetStartTime sets StartTime field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


