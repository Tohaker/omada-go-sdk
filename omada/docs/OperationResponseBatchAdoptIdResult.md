# OperationResponseBatchAdoptIdResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ErrorCode** | Pointer to **int32** |  | [optional] 
**Msg** | Pointer to **string** |  | [optional] 
**Result** | Pointer to [**BatchAdoptIdResult**](BatchAdoptIdResult.md) |  | [optional] 

## Methods

### NewOperationResponseBatchAdoptIdResult

`func NewOperationResponseBatchAdoptIdResult() *OperationResponseBatchAdoptIdResult`

NewOperationResponseBatchAdoptIdResult instantiates a new OperationResponseBatchAdoptIdResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOperationResponseBatchAdoptIdResultWithDefaults

`func NewOperationResponseBatchAdoptIdResultWithDefaults() *OperationResponseBatchAdoptIdResult`

NewOperationResponseBatchAdoptIdResultWithDefaults instantiates a new OperationResponseBatchAdoptIdResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetErrorCode

`func (o *OperationResponseBatchAdoptIdResult) GetErrorCode() int32`

GetErrorCode returns the ErrorCode field if non-nil, zero value otherwise.

### GetErrorCodeOk

`func (o *OperationResponseBatchAdoptIdResult) GetErrorCodeOk() (*int32, bool)`

GetErrorCodeOk returns a tuple with the ErrorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorCode

`func (o *OperationResponseBatchAdoptIdResult) SetErrorCode(v int32)`

SetErrorCode sets ErrorCode field to given value.

### HasErrorCode

`func (o *OperationResponseBatchAdoptIdResult) HasErrorCode() bool`

HasErrorCode returns a boolean if a field has been set.

### GetMsg

`func (o *OperationResponseBatchAdoptIdResult) GetMsg() string`

GetMsg returns the Msg field if non-nil, zero value otherwise.

### GetMsgOk

`func (o *OperationResponseBatchAdoptIdResult) GetMsgOk() (*string, bool)`

GetMsgOk returns a tuple with the Msg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMsg

`func (o *OperationResponseBatchAdoptIdResult) SetMsg(v string)`

SetMsg sets Msg field to given value.

### HasMsg

`func (o *OperationResponseBatchAdoptIdResult) HasMsg() bool`

HasMsg returns a boolean if a field has been set.

### GetResult

`func (o *OperationResponseBatchAdoptIdResult) GetResult() BatchAdoptIdResult`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *OperationResponseBatchAdoptIdResult) GetResultOk() (*BatchAdoptIdResult, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *OperationResponseBatchAdoptIdResult) SetResult(v BatchAdoptIdResult)`

SetResult sets Result field to given value.

### HasResult

`func (o *OperationResponseBatchAdoptIdResult) HasResult() bool`

HasResult returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


