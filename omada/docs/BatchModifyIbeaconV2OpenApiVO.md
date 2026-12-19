# BatchModifyIbeaconV2OpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Config** | Pointer to [**BatchConfigIotBtIbeaconV2OpenApiVO**](BatchConfigIotBtIbeaconV2OpenApiVO.md) | Ibeacon config. | [optional] 
**Ids** | Pointer to **[]string** | A set of Bluetooth Advertising entry ids to be modified. | [optional] 

## Methods

### NewBatchModifyIbeaconV2OpenApiVO

`func NewBatchModifyIbeaconV2OpenApiVO() *BatchModifyIbeaconV2OpenApiVO`

NewBatchModifyIbeaconV2OpenApiVO instantiates a new BatchModifyIbeaconV2OpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBatchModifyIbeaconV2OpenApiVOWithDefaults

`func NewBatchModifyIbeaconV2OpenApiVOWithDefaults() *BatchModifyIbeaconV2OpenApiVO`

NewBatchModifyIbeaconV2OpenApiVOWithDefaults instantiates a new BatchModifyIbeaconV2OpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConfig

`func (o *BatchModifyIbeaconV2OpenApiVO) GetConfig() BatchConfigIotBtIbeaconV2OpenApiVO`

GetConfig returns the Config field if non-nil, zero value otherwise.

### GetConfigOk

`func (o *BatchModifyIbeaconV2OpenApiVO) GetConfigOk() (*BatchConfigIotBtIbeaconV2OpenApiVO, bool)`

GetConfigOk returns a tuple with the Config field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfig

`func (o *BatchModifyIbeaconV2OpenApiVO) SetConfig(v BatchConfigIotBtIbeaconV2OpenApiVO)`

SetConfig sets Config field to given value.

### HasConfig

`func (o *BatchModifyIbeaconV2OpenApiVO) HasConfig() bool`

HasConfig returns a boolean if a field has been set.

### GetIds

`func (o *BatchModifyIbeaconV2OpenApiVO) GetIds() []string`

GetIds returns the Ids field if non-nil, zero value otherwise.

### GetIdsOk

`func (o *BatchModifyIbeaconV2OpenApiVO) GetIdsOk() (*[]string, bool)`

GetIdsOk returns a tuple with the Ids field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIds

`func (o *BatchModifyIbeaconV2OpenApiVO) SetIds(v []string)`

SetIds sets Ids field to given value.

### HasIds

`func (o *BatchModifyIbeaconV2OpenApiVO) HasIds() bool`

HasIds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


