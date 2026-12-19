# OperationResponseListOsgPortInfoVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ErrorCode** | Pointer to **int32** |  | [optional] 
**Msg** | Pointer to **string** |  | [optional] 
**Result** | Pointer to [**[]OsgPortInfoVO**](OsgPortInfoVO.md) |  | [optional] 

## Methods

### NewOperationResponseListOsgPortInfoVO

`func NewOperationResponseListOsgPortInfoVO() *OperationResponseListOsgPortInfoVO`

NewOperationResponseListOsgPortInfoVO instantiates a new OperationResponseListOsgPortInfoVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOperationResponseListOsgPortInfoVOWithDefaults

`func NewOperationResponseListOsgPortInfoVOWithDefaults() *OperationResponseListOsgPortInfoVO`

NewOperationResponseListOsgPortInfoVOWithDefaults instantiates a new OperationResponseListOsgPortInfoVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetErrorCode

`func (o *OperationResponseListOsgPortInfoVO) GetErrorCode() int32`

GetErrorCode returns the ErrorCode field if non-nil, zero value otherwise.

### GetErrorCodeOk

`func (o *OperationResponseListOsgPortInfoVO) GetErrorCodeOk() (*int32, bool)`

GetErrorCodeOk returns a tuple with the ErrorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorCode

`func (o *OperationResponseListOsgPortInfoVO) SetErrorCode(v int32)`

SetErrorCode sets ErrorCode field to given value.

### HasErrorCode

`func (o *OperationResponseListOsgPortInfoVO) HasErrorCode() bool`

HasErrorCode returns a boolean if a field has been set.

### GetMsg

`func (o *OperationResponseListOsgPortInfoVO) GetMsg() string`

GetMsg returns the Msg field if non-nil, zero value otherwise.

### GetMsgOk

`func (o *OperationResponseListOsgPortInfoVO) GetMsgOk() (*string, bool)`

GetMsgOk returns a tuple with the Msg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMsg

`func (o *OperationResponseListOsgPortInfoVO) SetMsg(v string)`

SetMsg sets Msg field to given value.

### HasMsg

`func (o *OperationResponseListOsgPortInfoVO) HasMsg() bool`

HasMsg returns a boolean if a field has been set.

### GetResult

`func (o *OperationResponseListOsgPortInfoVO) GetResult() []OsgPortInfoVO`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *OperationResponseListOsgPortInfoVO) GetResultOk() (*[]OsgPortInfoVO, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *OperationResponseListOsgPortInfoVO) SetResult(v []OsgPortInfoVO)`

SetResult sets Result field to given value.

### HasResult

`func (o *OperationResponseListOsgPortInfoVO) HasResult() bool`

HasResult returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


