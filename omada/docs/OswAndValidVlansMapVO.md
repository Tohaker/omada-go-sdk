# OswAndValidVlansMapVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**LagIdVlansMap** | Pointer to [**map[string][]NetworkVO**](NetworkVO.md) | VLAN networks available on each LAG of the device. The map key is the LAG ID, and the map value is the list of VLAN networks on that LAG. | [optional] 
**PortVlansMap** | Pointer to [**map[string][]NetworkVO**](NetworkVO.md) | VLAN networks available on each port of the device. The map key is the port ID, and the map value is the list of VLAN networks on that port. | [optional] 
**StandardPortVlansMap** | Pointer to [**map[string][]NetworkVO**](NetworkVO.md) | VLAN networks available on each standard port of the device. The map key is the standard port, and the map value is the list of VLAN networks on that port. | [optional] 

## Methods

### NewOswAndValidVlansMapVO

`func NewOswAndValidVlansMapVO() *OswAndValidVlansMapVO`

NewOswAndValidVlansMapVO instantiates a new OswAndValidVlansMapVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOswAndValidVlansMapVOWithDefaults

`func NewOswAndValidVlansMapVOWithDefaults() *OswAndValidVlansMapVO`

NewOswAndValidVlansMapVOWithDefaults instantiates a new OswAndValidVlansMapVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLagIdVlansMap

`func (o *OswAndValidVlansMapVO) GetLagIdVlansMap() map[string][]NetworkVO`

GetLagIdVlansMap returns the LagIdVlansMap field if non-nil, zero value otherwise.

### GetLagIdVlansMapOk

`func (o *OswAndValidVlansMapVO) GetLagIdVlansMapOk() (*map[string][]NetworkVO, bool)`

GetLagIdVlansMapOk returns a tuple with the LagIdVlansMap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLagIdVlansMap

`func (o *OswAndValidVlansMapVO) SetLagIdVlansMap(v map[string][]NetworkVO)`

SetLagIdVlansMap sets LagIdVlansMap field to given value.

### HasLagIdVlansMap

`func (o *OswAndValidVlansMapVO) HasLagIdVlansMap() bool`

HasLagIdVlansMap returns a boolean if a field has been set.

### GetPortVlansMap

`func (o *OswAndValidVlansMapVO) GetPortVlansMap() map[string][]NetworkVO`

GetPortVlansMap returns the PortVlansMap field if non-nil, zero value otherwise.

### GetPortVlansMapOk

`func (o *OswAndValidVlansMapVO) GetPortVlansMapOk() (*map[string][]NetworkVO, bool)`

GetPortVlansMapOk returns a tuple with the PortVlansMap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortVlansMap

`func (o *OswAndValidVlansMapVO) SetPortVlansMap(v map[string][]NetworkVO)`

SetPortVlansMap sets PortVlansMap field to given value.

### HasPortVlansMap

`func (o *OswAndValidVlansMapVO) HasPortVlansMap() bool`

HasPortVlansMap returns a boolean if a field has been set.

### GetStandardPortVlansMap

`func (o *OswAndValidVlansMapVO) GetStandardPortVlansMap() map[string][]NetworkVO`

GetStandardPortVlansMap returns the StandardPortVlansMap field if non-nil, zero value otherwise.

### GetStandardPortVlansMapOk

`func (o *OswAndValidVlansMapVO) GetStandardPortVlansMapOk() (*map[string][]NetworkVO, bool)`

GetStandardPortVlansMapOk returns a tuple with the StandardPortVlansMap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStandardPortVlansMap

`func (o *OswAndValidVlansMapVO) SetStandardPortVlansMap(v map[string][]NetworkVO)`

SetStandardPortVlansMap sets StandardPortVlansMap field to given value.

### HasStandardPortVlansMap

`func (o *OswAndValidVlansMapVO) HasStandardPortVlansMap() bool`

HasStandardPortVlansMap returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


