# OperationResponseCloudUserInfoMap

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ErrorCode** | Pointer to **int32** |  | [optional] 
**Msg** | Pointer to **string** |  | [optional] 
**Result** | Pointer to **map[string]map[string]interface{}** | Cloud user information. The map key is the information field name (accountName, roleType, or roleDetail), and the map value is the corresponding value. | [optional] 

## Methods

### NewOperationResponseCloudUserInfoMap

`func NewOperationResponseCloudUserInfoMap() *OperationResponseCloudUserInfoMap`

NewOperationResponseCloudUserInfoMap instantiates a new OperationResponseCloudUserInfoMap object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOperationResponseCloudUserInfoMapWithDefaults

`func NewOperationResponseCloudUserInfoMapWithDefaults() *OperationResponseCloudUserInfoMap`

NewOperationResponseCloudUserInfoMapWithDefaults instantiates a new OperationResponseCloudUserInfoMap object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetErrorCode

`func (o *OperationResponseCloudUserInfoMap) GetErrorCode() int32`

GetErrorCode returns the ErrorCode field if non-nil, zero value otherwise.

### GetErrorCodeOk

`func (o *OperationResponseCloudUserInfoMap) GetErrorCodeOk() (*int32, bool)`

GetErrorCodeOk returns a tuple with the ErrorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorCode

`func (o *OperationResponseCloudUserInfoMap) SetErrorCode(v int32)`

SetErrorCode sets ErrorCode field to given value.

### HasErrorCode

`func (o *OperationResponseCloudUserInfoMap) HasErrorCode() bool`

HasErrorCode returns a boolean if a field has been set.

### GetMsg

`func (o *OperationResponseCloudUserInfoMap) GetMsg() string`

GetMsg returns the Msg field if non-nil, zero value otherwise.

### GetMsgOk

`func (o *OperationResponseCloudUserInfoMap) GetMsgOk() (*string, bool)`

GetMsgOk returns a tuple with the Msg field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMsg

`func (o *OperationResponseCloudUserInfoMap) SetMsg(v string)`

SetMsg sets Msg field to given value.

### HasMsg

`func (o *OperationResponseCloudUserInfoMap) HasMsg() bool`

HasMsg returns a boolean if a field has been set.

### GetResult

`func (o *OperationResponseCloudUserInfoMap) GetResult() map[string]map[string]interface{}`

GetResult returns the Result field if non-nil, zero value otherwise.

### GetResultOk

`func (o *OperationResponseCloudUserInfoMap) GetResultOk() (*map[string]map[string]interface{}, bool)`

GetResultOk returns a tuple with the Result field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResult

`func (o *OperationResponseCloudUserInfoMap) SetResult(v map[string]map[string]interface{})`

SetResult sets Result field to given value.

### HasResult

`func (o *OperationResponseCloudUserInfoMap) HasResult() bool`

HasResult returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


