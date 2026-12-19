# ChannelUpgrade

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Channel** | Pointer to **int32** | Channel should be a value as follows: 0: stable; 1: Release Candidate; 2: beta. | [optional] 

## Methods

### NewChannelUpgrade

`func NewChannelUpgrade() *ChannelUpgrade`

NewChannelUpgrade instantiates a new ChannelUpgrade object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewChannelUpgradeWithDefaults

`func NewChannelUpgradeWithDefaults() *ChannelUpgrade`

NewChannelUpgradeWithDefaults instantiates a new ChannelUpgrade object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChannel

`func (o *ChannelUpgrade) GetChannel() int32`

GetChannel returns the Channel field if non-nil, zero value otherwise.

### GetChannelOk

`func (o *ChannelUpgrade) GetChannelOk() (*int32, bool)`

GetChannelOk returns a tuple with the Channel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannel

`func (o *ChannelUpgrade) SetChannel(v int32)`

SetChannel sets Channel field to given value.

### HasChannel

`func (o *ChannelUpgrade) HasChannel() bool`

HasChannel returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


