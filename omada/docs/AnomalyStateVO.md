# AnomalyStateVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Critical** | Pointer to **int32** | Number of critical anomalies | [optional] 
**Error** | Pointer to **int32** | Number of error anomalies | [optional] 
**Info** | Pointer to **int32** | Number of informational anomalies | [optional] 
**Warning** | Pointer to **int32** | Number of warning anomalies | [optional] 

## Methods

### NewAnomalyStateVO

`func NewAnomalyStateVO() *AnomalyStateVO`

NewAnomalyStateVO instantiates a new AnomalyStateVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAnomalyStateVOWithDefaults

`func NewAnomalyStateVOWithDefaults() *AnomalyStateVO`

NewAnomalyStateVOWithDefaults instantiates a new AnomalyStateVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCritical

`func (o *AnomalyStateVO) GetCritical() int32`

GetCritical returns the Critical field if non-nil, zero value otherwise.

### GetCriticalOk

`func (o *AnomalyStateVO) GetCriticalOk() (*int32, bool)`

GetCriticalOk returns a tuple with the Critical field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCritical

`func (o *AnomalyStateVO) SetCritical(v int32)`

SetCritical sets Critical field to given value.

### HasCritical

`func (o *AnomalyStateVO) HasCritical() bool`

HasCritical returns a boolean if a field has been set.

### GetError

`func (o *AnomalyStateVO) GetError() int32`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *AnomalyStateVO) GetErrorOk() (*int32, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *AnomalyStateVO) SetError(v int32)`

SetError sets Error field to given value.

### HasError

`func (o *AnomalyStateVO) HasError() bool`

HasError returns a boolean if a field has been set.

### GetInfo

`func (o *AnomalyStateVO) GetInfo() int32`

GetInfo returns the Info field if non-nil, zero value otherwise.

### GetInfoOk

`func (o *AnomalyStateVO) GetInfoOk() (*int32, bool)`

GetInfoOk returns a tuple with the Info field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInfo

`func (o *AnomalyStateVO) SetInfo(v int32)`

SetInfo sets Info field to given value.

### HasInfo

`func (o *AnomalyStateVO) HasInfo() bool`

HasInfo returns a boolean if a field has been set.

### GetWarning

`func (o *AnomalyStateVO) GetWarning() int32`

GetWarning returns the Warning field if non-nil, zero value otherwise.

### GetWarningOk

`func (o *AnomalyStateVO) GetWarningOk() (*int32, bool)`

GetWarningOk returns a tuple with the Warning field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWarning

`func (o *AnomalyStateVO) SetWarning(v int32)`

SetWarning sets Warning field to given value.

### HasWarning

`func (o *AnomalyStateVO) HasWarning() bool`

HasWarning returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


