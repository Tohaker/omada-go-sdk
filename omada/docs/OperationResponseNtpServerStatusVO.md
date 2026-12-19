# OperationResponseNtpServerStatusVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ErrorCode** | Pointer to **int32** |  | [optional] 
**Msg** | Pointer to **string** |  | [optional] 
**Result** | Pointer to [**NtpServerStatusVO**](NtpServerStatusVO.md) |  | [optional] 

## Methods

### NewOperationResponseNtpServerStatusVO

`func NewOperationResponseNtpServerStatusVO() *OperationResponseNtpServerStatusVO`

NewOperationResponseNtpServerStatusVO instantiates a new OperationResponseNtpServerStatusVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOperationResponseNtpServerStatusVOWithDefaults

`func NewOperationResponseNtpServerStatusVOWithDefaults() *OperationResponseNtpServerStatusVO`

NewOperationResponseNtpServerStatusVOWithDefaults instantiates a new OperationResponseNtpServerStatusVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetErrorCode

`func (o *OperationResponseNtpServerStatusVO) GetErrorCode() int32`

GetErrorCode returns the ErrorCode field if non-nil, zero value otherwise.

### GetErrorCodeOk

`func (o *OperationResponseNtpServerStatusVO) GetErrorCodeOk() (*int32, bool)`

GetErrorCodeOk returns a tuple with the ErrorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorCode

`func (o *OperationResponseNtpServerStatusVO) SetErrorCode(v int32)`

SetErrorCode sets ErrorCode field to given value.

### HasErrorCode

`func (o *OperationResponseNtpServerStatusVO) HasErrorCode() bool`

HasErrorCode returns a boolean if a field has been set.

### GetMsg

`func (o *OperationResponseNtpServerStatusVO) GetMsg() string`

GetMsg returns the Msg field if non-nil, zero value otherwise.

### GetMsgOk

`func (o *OperationResponseNtpServerStatusVO) GetMsgOk() (*string, bool)`

GetMsgOk returns a tuple with the Msg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMsg

`func (o *OperationResponseNtpServerStatusVO) SetMsg(v string)`

SetMsg sets Msg field to given value.

### HasMsg

`func (o *OperationResponseNtpServerStatusVO) HasMsg() bool`

HasMsg returns a boolean if a field has been set.

### GetResult

`func (o *OperationResponseNtpServerStatusVO) GetResult() NtpServerStatusVO`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *OperationResponseNtpServerStatusVO) GetResultOk() (*NtpServerStatusVO, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *OperationResponseNtpServerStatusVO) SetResult(v NtpServerStatusVO)`

SetResult sets Result field to given value.

### HasResult

`func (o *OperationResponseNtpServerStatusVO) HasResult() bool`

HasResult returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


