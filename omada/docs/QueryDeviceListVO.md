# QueryDeviceListVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Macs** | Pointer to **[]string** | MAC address list of the devices to query. | [optional] 
**StackIds** | Pointer to **[]string** | Stack ID list of the stacks to query. | [optional] 

## Methods

### NewQueryDeviceListVO

`func NewQueryDeviceListVO() *QueryDeviceListVO`

NewQueryDeviceListVO instantiates a new QueryDeviceListVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewQueryDeviceListVOWithDefaults

`func NewQueryDeviceListVOWithDefaults() *QueryDeviceListVO`

NewQueryDeviceListVOWithDefaults instantiates a new QueryDeviceListVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMacs

`func (o *QueryDeviceListVO) GetMacs() []string`

GetMacs returns the Macs field if non-nil, zero value otherwise.

### GetMacsOk

`func (o *QueryDeviceListVO) GetMacsOk() (*[]string, bool)`

GetMacsOk returns a tuple with the Macs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMacs

`func (o *QueryDeviceListVO) SetMacs(v []string)`

SetMacs sets Macs field to given value.

### HasMacs

`func (o *QueryDeviceListVO) HasMacs() bool`

HasMacs returns a boolean if a field has been set.

### GetStackIds

`func (o *QueryDeviceListVO) GetStackIds() []string`

GetStackIds returns the StackIds field if non-nil, zero value otherwise.

### GetStackIdsOk

`func (o *QueryDeviceListVO) GetStackIdsOk() (*[]string, bool)`

GetStackIdsOk returns a tuple with the StackIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStackIds

`func (o *QueryDeviceListVO) SetStackIds(v []string)`

SetStackIds sets StackIds field to given value.

### HasStackIds

`func (o *QueryDeviceListVO) HasStackIds() bool`

HasStackIds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


