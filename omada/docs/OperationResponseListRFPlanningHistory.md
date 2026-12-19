# OperationResponseListRFPlanningHistory

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ErrorCode** | Pointer to **int32** |  | [optional] 
**Msg** | Pointer to **string** |  | [optional] 
**Result** | Pointer to [**[]RFPlanningHistory**](RFPlanningHistory.md) |  | [optional] 

## Methods

### NewOperationResponseListRFPlanningHistory

`func NewOperationResponseListRFPlanningHistory() *OperationResponseListRFPlanningHistory`

NewOperationResponseListRFPlanningHistory instantiates a new OperationResponseListRFPlanningHistory object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOperationResponseListRFPlanningHistoryWithDefaults

`func NewOperationResponseListRFPlanningHistoryWithDefaults() *OperationResponseListRFPlanningHistory`

NewOperationResponseListRFPlanningHistoryWithDefaults instantiates a new OperationResponseListRFPlanningHistory object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetErrorCode

`func (o *OperationResponseListRFPlanningHistory) GetErrorCode() int32`

GetErrorCode returns the ErrorCode field if non-nil, zero value otherwise.

### GetErrorCodeOk

`func (o *OperationResponseListRFPlanningHistory) GetErrorCodeOk() (*int32, bool)`

GetErrorCodeOk returns a tuple with the ErrorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorCode

`func (o *OperationResponseListRFPlanningHistory) SetErrorCode(v int32)`

SetErrorCode sets ErrorCode field to given value.

### HasErrorCode

`func (o *OperationResponseListRFPlanningHistory) HasErrorCode() bool`

HasErrorCode returns a boolean if a field has been set.

### GetMsg

`func (o *OperationResponseListRFPlanningHistory) GetMsg() string`

GetMsg returns the Msg field if non-nil, zero value otherwise.

### GetMsgOk

`func (o *OperationResponseListRFPlanningHistory) GetMsgOk() (*string, bool)`

GetMsgOk returns a tuple with the Msg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMsg

`func (o *OperationResponseListRFPlanningHistory) SetMsg(v string)`

SetMsg sets Msg field to given value.

### HasMsg

`func (o *OperationResponseListRFPlanningHistory) HasMsg() bool`

HasMsg returns a boolean if a field has been set.

### GetResult

`func (o *OperationResponseListRFPlanningHistory) GetResult() []RFPlanningHistory`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *OperationResponseListRFPlanningHistory) GetResultOk() (*[]RFPlanningHistory, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *OperationResponseListRFPlanningHistory) SetResult(v []RFPlanningHistory)`

SetResult sets Result field to given value.

### HasResult

`func (o *OperationResponseListRFPlanningHistory) HasResult() bool`

HasResult returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


