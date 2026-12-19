# ApPairingWindowResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ErrorCode** | Pointer to **int32** |  | [optional] 
**Msg** | Pointer to **string** |  | [optional] 
**Result** | Pointer to **string** | AP name. The default value is the MAC address of the AP. | [optional] 

## Methods

### NewApPairingWindowResponse

`func NewApPairingWindowResponse() *ApPairingWindowResponse`

NewApPairingWindowResponse instantiates a new ApPairingWindowResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApPairingWindowResponseWithDefaults

`func NewApPairingWindowResponseWithDefaults() *ApPairingWindowResponse`

NewApPairingWindowResponseWithDefaults instantiates a new ApPairingWindowResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetErrorCode

`func (o *ApPairingWindowResponse) GetErrorCode() int32`

GetErrorCode returns the ErrorCode field if non-nil, zero value otherwise.

### GetErrorCodeOk

`func (o *ApPairingWindowResponse) GetErrorCodeOk() (*int32, bool)`

GetErrorCodeOk returns a tuple with the ErrorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorCode

`func (o *ApPairingWindowResponse) SetErrorCode(v int32)`

SetErrorCode sets ErrorCode field to given value.

### HasErrorCode

`func (o *ApPairingWindowResponse) HasErrorCode() bool`

HasErrorCode returns a boolean if a field has been set.

### GetMsg

`func (o *ApPairingWindowResponse) GetMsg() string`

GetMsg returns the Msg field if non-nil, zero value otherwise.

### GetMsgOk

`func (o *ApPairingWindowResponse) GetMsgOk() (*string, bool)`

GetMsgOk returns a tuple with the Msg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMsg

`func (o *ApPairingWindowResponse) SetMsg(v string)`

SetMsg sets Msg field to given value.

### HasMsg

`func (o *ApPairingWindowResponse) HasMsg() bool`

HasMsg returns a boolean if a field has been set.

### GetResult

`func (o *ApPairingWindowResponse) GetResult() string`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *ApPairingWindowResponse) GetResultOk() (*string, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *ApPairingWindowResponse) SetResult(v string)`

SetResult sets Result field to given value.

### HasResult

`func (o *ApPairingWindowResponse) HasResult() bool`

HasResult returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


