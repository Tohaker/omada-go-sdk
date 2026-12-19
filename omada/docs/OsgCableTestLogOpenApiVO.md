# OsgCableTestLogOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CancelPortList** | Pointer to [**[]BriefPortInfoOpenApiVO**](BriefPortInfoOpenApiVO.md) | Device ports that were not detected due to cancel. Used for type 2 | [optional] 
**CompletePortList** | Pointer to [**[]BriefPortInfoOpenApiVO**](BriefPortInfoOpenApiVO.md) | Device Ports that have been tested completely. Used for type 1,2,3 | [optional] 
**TestPortList** | Pointer to [**[]BriefPortInfoOpenApiVO**](BriefPortInfoOpenApiVO.md) | Device all test port. Used for type 0 | [optional] 
**TimeoutPortList** | Pointer to [**[]BriefPortInfoOpenApiVO**](BriefPortInfoOpenApiVO.md) | Device timeout ports. Used for type 3 | [optional] 
**Timestamp** | Pointer to **int64** | Timestamp of the log | [optional] 
**Type** | Pointer to **int32** | Log type. It should be a value as follows: 0:start test. 1: test done. 2:test interrupts 3:time out | [optional] 

## Methods

### NewOsgCableTestLogOpenApiVO

`func NewOsgCableTestLogOpenApiVO() *OsgCableTestLogOpenApiVO`

NewOsgCableTestLogOpenApiVO instantiates a new OsgCableTestLogOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOsgCableTestLogOpenApiVOWithDefaults

`func NewOsgCableTestLogOpenApiVOWithDefaults() *OsgCableTestLogOpenApiVO`

NewOsgCableTestLogOpenApiVOWithDefaults instantiates a new OsgCableTestLogOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCancelPortList

`func (o *OsgCableTestLogOpenApiVO) GetCancelPortList() []BriefPortInfoOpenApiVO`

GetCancelPortList returns the CancelPortList field if non-nil, zero value otherwise.

### GetCancelPortListOk

`func (o *OsgCableTestLogOpenApiVO) GetCancelPortListOk() (*[]BriefPortInfoOpenApiVO, bool)`

GetCancelPortListOk returns a tuple with the CancelPortList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCancelPortList

`func (o *OsgCableTestLogOpenApiVO) SetCancelPortList(v []BriefPortInfoOpenApiVO)`

SetCancelPortList sets CancelPortList field to given value.

### HasCancelPortList

`func (o *OsgCableTestLogOpenApiVO) HasCancelPortList() bool`

HasCancelPortList returns a boolean if a field has been set.

### GetCompletePortList

`func (o *OsgCableTestLogOpenApiVO) GetCompletePortList() []BriefPortInfoOpenApiVO`

GetCompletePortList returns the CompletePortList field if non-nil, zero value otherwise.

### GetCompletePortListOk

`func (o *OsgCableTestLogOpenApiVO) GetCompletePortListOk() (*[]BriefPortInfoOpenApiVO, bool)`

GetCompletePortListOk returns a tuple with the CompletePortList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompletePortList

`func (o *OsgCableTestLogOpenApiVO) SetCompletePortList(v []BriefPortInfoOpenApiVO)`

SetCompletePortList sets CompletePortList field to given value.

### HasCompletePortList

`func (o *OsgCableTestLogOpenApiVO) HasCompletePortList() bool`

HasCompletePortList returns a boolean if a field has been set.

### GetTestPortList

`func (o *OsgCableTestLogOpenApiVO) GetTestPortList() []BriefPortInfoOpenApiVO`

GetTestPortList returns the TestPortList field if non-nil, zero value otherwise.

### GetTestPortListOk

`func (o *OsgCableTestLogOpenApiVO) GetTestPortListOk() (*[]BriefPortInfoOpenApiVO, bool)`

GetTestPortListOk returns a tuple with the TestPortList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestPortList

`func (o *OsgCableTestLogOpenApiVO) SetTestPortList(v []BriefPortInfoOpenApiVO)`

SetTestPortList sets TestPortList field to given value.

### HasTestPortList

`func (o *OsgCableTestLogOpenApiVO) HasTestPortList() bool`

HasTestPortList returns a boolean if a field has been set.

### GetTimeoutPortList

`func (o *OsgCableTestLogOpenApiVO) GetTimeoutPortList() []BriefPortInfoOpenApiVO`

GetTimeoutPortList returns the TimeoutPortList field if non-nil, zero value otherwise.

### GetTimeoutPortListOk

`func (o *OsgCableTestLogOpenApiVO) GetTimeoutPortListOk() (*[]BriefPortInfoOpenApiVO, bool)`

GetTimeoutPortListOk returns a tuple with the TimeoutPortList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeoutPortList

`func (o *OsgCableTestLogOpenApiVO) SetTimeoutPortList(v []BriefPortInfoOpenApiVO)`

SetTimeoutPortList sets TimeoutPortList field to given value.

### HasTimeoutPortList

`func (o *OsgCableTestLogOpenApiVO) HasTimeoutPortList() bool`

HasTimeoutPortList returns a boolean if a field has been set.

### GetTimestamp

`func (o *OsgCableTestLogOpenApiVO) GetTimestamp() int64`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *OsgCableTestLogOpenApiVO) GetTimestampOk() (*int64, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *OsgCableTestLogOpenApiVO) SetTimestamp(v int64)`

SetTimestamp sets Timestamp field to given value.

### HasTimestamp

`func (o *OsgCableTestLogOpenApiVO) HasTimestamp() bool`

HasTimestamp returns a boolean if a field has been set.

### GetType

`func (o *OsgCableTestLogOpenApiVO) GetType() int32`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OsgCableTestLogOpenApiVO) GetTypeOk() (*int32, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OsgCableTestLogOpenApiVO) SetType(v int32)`

SetType sets Type field to given value.

### HasType

`func (o *OsgCableTestLogOpenApiVO) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


