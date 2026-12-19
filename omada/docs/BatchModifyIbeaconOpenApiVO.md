# BatchModifyIbeaconOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Config** | Pointer to [**BatchConfigIotBtIbeaconOpenApiVO**](BatchConfigIotBtIbeaconOpenApiVO.md) | Ibeacon config. | [optional] 
**Ids** | Pointer to **[]string** | A set of Bluetooth Advertising entry ids to be modified. | [optional] 

## Methods

### NewBatchModifyIbeaconOpenApiVO

`func NewBatchModifyIbeaconOpenApiVO() *BatchModifyIbeaconOpenApiVO`

NewBatchModifyIbeaconOpenApiVO instantiates a new BatchModifyIbeaconOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBatchModifyIbeaconOpenApiVOWithDefaults

`func NewBatchModifyIbeaconOpenApiVOWithDefaults() *BatchModifyIbeaconOpenApiVO`

NewBatchModifyIbeaconOpenApiVOWithDefaults instantiates a new BatchModifyIbeaconOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConfig

`func (o *BatchModifyIbeaconOpenApiVO) GetConfig() BatchConfigIotBtIbeaconOpenApiVO`

GetConfig returns the Config field if non-nil, zero value otherwise.

### GetConfigOk

`func (o *BatchModifyIbeaconOpenApiVO) GetConfigOk() (*BatchConfigIotBtIbeaconOpenApiVO, bool)`

GetConfigOk returns a tuple with the Config field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfig

`func (o *BatchModifyIbeaconOpenApiVO) SetConfig(v BatchConfigIotBtIbeaconOpenApiVO)`

SetConfig sets Config field to given value.

### HasConfig

`func (o *BatchModifyIbeaconOpenApiVO) HasConfig() bool`

HasConfig returns a boolean if a field has been set.

### GetIds

`func (o *BatchModifyIbeaconOpenApiVO) GetIds() []string`

GetIds returns the Ids field if non-nil, zero value otherwise.

### GetIdsOk

`func (o *BatchModifyIbeaconOpenApiVO) GetIdsOk() (*[]string, bool)`

GetIdsOk returns a tuple with the Ids field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIds

`func (o *BatchModifyIbeaconOpenApiVO) SetIds(v []string)`

SetIds sets Ids field to given value.

### HasIds

`func (o *BatchModifyIbeaconOpenApiVO) HasIds() bool`

HasIds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


